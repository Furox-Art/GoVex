package lsp

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/newoxanamerym/GoVex/internal/cli"
	"github.com/newoxanamerym/GoVex/internal/diag"
	"github.com/newoxanamerym/GoVex/internal/modfile"
	"github.com/newoxanamerym/GoVex/internal/parser"
	"github.com/newoxanamerym/GoVex/internal/vex"
)

// Server is a lightweight, zero-dependency GoVex Language Server (LSP over JSON-RPC 2.0 stdio).
type Server struct {
	in    *bufio.Reader
	out   io.Writer
	mu    sync.Mutex
	docs  map[string]string // URI -> latest document text
	gopls *goplsManager
}

// NewServer creates a new LSP server reading from in and writing to out.
func NewServer(in io.Reader, out io.Writer) *Server {
	return &Server{
		in:    bufio.NewReader(in),
		out:   out,
		docs:  make(map[string]string),
		gopls: newGoplsManager(),
	}
}

type rpcMessage struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method,omitempty"`
	Params  json.RawMessage `json:"params,omitempty"`
	Result  any             `json:"result,omitempty"`
}

// Serve runs the main JSON-RPC message loop until EOF or exit.
func (s *Server) Serve() error {
	defer func() {
		if s.gopls != nil {
			s.gopls.CloseAll()
		}
	}()
	for {
		body, err := s.readMessage()
		if err != nil {
			if errors.Is(err, io.EOF) {
				return nil
			}
			return err
		}

		var msg rpcMessage
		if err := json.Unmarshal(body, &msg); err != nil {
			continue
		}

		if shouldExit := s.handleMessage(msg); shouldExit {
			return nil
		}
	}
}

func (s *Server) handleMessage(msg rpcMessage) bool {
	switch msg.Method {
	case "initialize":
		s.sendResponse(msg.ID, map[string]any{
			"capabilities": map[string]any{
				"textDocumentSync": 1, // Full sync
				"completionProvider": map[string]any{
					"triggerCharacters": []string{"@", `"`, "{", "."},
				},
				"hoverProvider":      true,
				"definitionProvider": true,
			},
			"serverInfo": map[string]any{
				"name":    "gox-lsp",
				"version": "0.2.0",
			},
		})

	case "shutdown":
		if s.gopls != nil {
			s.gopls.CloseAll()
		}
		s.sendResponse(msg.ID, nil)

	case "exit":
		if s.gopls != nil {
			s.gopls.CloseAll()
		}
		return true

	case "textDocument/didOpen":
		var p struct {
			TextDocument struct {
				URI  string `json:"uri"`
				Text string `json:"text"`
			} `json:"textDocument"`
		}
		if json.Unmarshal(msg.Params, &p) == nil {
			s.docs[p.TextDocument.URI] = p.TextDocument.Text
			s.syncShadow(p.TextDocument.URI, p.TextDocument.Text)
			s.publishDiagnostics(p.TextDocument.URI, p.TextDocument.Text, true)
		}

	case "textDocument/didChange":
		var p struct {
			TextDocument struct {
				URI string `json:"uri"`
			} `json:"textDocument"`
			ContentChanges []struct {
				Text string `json:"text"`
			} `json:"contentChanges"`
		}
		if json.Unmarshal(msg.Params, &p) == nil && len(p.ContentChanges) > 0 {
			text := p.ContentChanges[len(p.ContentChanges)-1].Text
			s.docs[p.TextDocument.URI] = text
			s.syncShadow(p.TextDocument.URI, text)
			s.publishDiagnostics(p.TextDocument.URI, text, false)
		}

	case "textDocument/didSave":
		var p struct {
			TextDocument struct {
				URI string `json:"uri"`
			} `json:"textDocument"`
		}
		if json.Unmarshal(msg.Params, &p) == nil {
			if text, ok := s.docs[p.TextDocument.URI]; ok {
				s.syncShadow(p.TextDocument.URI, text)
				s.publishDiagnostics(p.TextDocument.URI, text, true)
			}
		}

	case "textDocument/completion":
		var p struct {
			TextDocument struct {
				URI string `json:"uri"`
			} `json:"textDocument"`
			Position struct {
				Line      int `json:"line"`
				Character int `json:"character"`
			} `json:"position"`
		}
		if json.Unmarshal(msg.Params, &p) == nil {
			items := s.complete(p.TextDocument.URI, p.Position.Line, p.Position.Character)
			s.sendResponse(msg.ID, map[string]any{
				"isIncomplete": false,
				"items":        items,
			})
		}

	case "textDocument/hover":
		var p struct {
			TextDocument struct {
				URI string `json:"uri"`
			} `json:"textDocument"`
			Position struct {
				Line      int `json:"line"`
				Character int `json:"character"`
			} `json:"position"`
		}
		if json.Unmarshal(msg.Params, &p) == nil {
			s.sendResponse(msg.ID, s.hover(p.TextDocument.URI, p.Position.Line, p.Position.Character))
		}

	case "textDocument/definition":
		var p struct {
			TextDocument struct {
				URI string `json:"uri"`
			} `json:"textDocument"`
			Position struct {
				Line      int `json:"line"`
				Character int `json:"character"`
			} `json:"position"`
		}
		if json.Unmarshal(msg.Params, &p) == nil {
			s.sendResponse(msg.ID, s.definition(p.TextDocument.URI, p.Position.Line, p.Position.Character))
		}
	}
	return false
}

type lspDiagnostic struct {
	Range    lspRange `json:"range"`
	Severity int      `json:"severity"` // 1=Error, 2=Warning
	Code     string   `json:"code,omitempty"`
	Source   string   `json:"source"`
	Message  string   `json:"message"`
}

type lspRange struct {
	Start lspPosition `json:"start"`
	End   lspPosition `json:"end"`
}

type lspPosition struct {
	Line      int `json:"line"`
	Character int `json:"character"`
}

func (s *Server) publishDiagnostics(uri, text string, runGoCheck bool) {
	filePath := uriToPath(uri)
	diags := ValidateDocument(filePath, text)
	if len(diags) == 0 && runGoCheck && filePath != "" && !modfile.IsModFile(filepath.Base(filePath)) {
		diags = append(diags, typecheckGoInProject(filePath, text)...)
	}
	lspDiags := make([]lspDiagnostic, 0, len(diags))
	for _, d := range diags {
		line := d.Line - 1
		if line < 0 {
			line = 0
		}
		col := d.Col - 1
		if col < 0 {
			col = 0
		}
		sev := 1
		if d.Severity == diag.Warning {
			sev = 2
		}
		msg := d.Message
		if len(d.Hints) > 0 {
			msg += "\n" + strings.Join(d.Hints, "\n")
		}
		lspDiags = append(lspDiags, lspDiagnostic{
			Range: lspRange{
				Start: lspPosition{Line: line, Character: col},
				End:   lspPosition{Line: line, Character: col + 20},
			},
			Severity: sev,
			Code:     d.Code,
			Source:   "vex",
			Message:  msg,
		})
	}

	s.sendNotification("textDocument/publishDiagnostics", map[string]any{
		"uri":         uri,
		"diagnostics": lspDiags,
	})
}

// ValidateDocument validates a .gox or _mod.gox file in memory and returns structured diagnostics.
func ValidateDocument(filePath, text string) diag.List {
	base := filepath.Base(filePath)
	if modfile.IsModFile(base) {
		mf, err := modfile.ParseWithName(base, text)
		if err != nil {
			var list diag.List
			if errors.As(err, &list) {
				return list
			}
			return diag.List{{File: base, Line: 1, Code: "E010", Severity: diag.Error, Message: err.Error()}}
		}
		if filePath != "" {
			mf.RootDir = filepath.Dir(filePath)
			return mf.ValidatePaths()
		}
		return nil
	}

	astFile, err := parser.Parse(text)
	if err != nil {
		line := extractLineFromErr(err.Error())
		return diag.List{{
			File:     base,
			Line:     line,
			Code:     "E000",
			Severity: diag.Error,
			Message:  err.Error(),
		}}
	}

	opts := vex.DefaultOptions()
	opts.SourceFile = filePath
	if filePath != "" {
		opts.SourceDir = filepath.Dir(filePath)
		if mf := findModFileUp(filepath.Dir(filePath)); mf != nil {
			opts.ModFile = mf
			opts.GenModule = "__gox_internal__"
			opts.ProjectDir = mf.RootDir
		}
	}

	if _, err := vex.Compile(astFile, opts); err != nil {
		var list diag.List
		if errors.As(err, &list) {
			return list
		}
		var single diag.Diagnostic
		if errors.As(err, &single) {
			return diag.List{single}
		}
		return diag.List{{
			File:     base,
			Line:     1,
			Code:     "E000",
			Severity: diag.Error,
			Message:  err.Error(),
		}}
	}
	return nil
}

func (s *Server) syncShadow(uri, text string) (*goplsClient, string, shadowDoc) {
	filePath := uriToPath(uri)
	if s.gopls == nil || filePath == "" || !strings.HasSuffix(filePath, ".gox") || modfile.IsModFile(filepath.Base(filePath)) {
		return nil, "", shadowDoc{}
	}
	client, err := s.gopls.ClientFor(filePath)
	if err != nil {
		return nil, "", shadowDoc{}
	}
	shadowURI, doc, err := client.SyncShadow(filePath, uri, text)
	if err != nil {
		return nil, "", shadowDoc{}
	}
	return client, shadowURI, doc
}

func (s *Server) hover(uri string, line, char int) any {
	text, ok := s.docs[uri]
	if !ok {
		return nil
	}
	if h := s.goxSymbolHover(uri, text, line, char); h != nil {
		return h
	}
	client, shadowURI, doc := s.syncShadow(uri, text)
	if client == nil {
		return nil
	}
	shadowCol := char + doc.ColDeltas[line]
	if shadowCol < 0 {
		shadowCol = 0
	}
	res, err := client.Hover(shadowURI, line, shadowCol)
	if err != nil {
		return nil
	}
	return res
}

func (s *Server) definition(uri string, line, char int) any {
	text, ok := s.docs[uri]
	if !ok {
		return nil
	}
	if loc := s.goxComponentDefinition(uri, text, line, char); loc != nil {
		return loc
	}
	client, shadowURI, doc := s.syncShadow(uri, text)
	if client == nil {
		return nil
	}
	shadowCol := char + doc.ColDeltas[line]
	if shadowCol < 0 {
		shadowCol = 0
	}
	res, err := client.Definition(shadowURI, line, shadowCol)
	if err != nil {
		return nil
	}
	return res
}

func (s *Server) goxSymbolHover(uri, text string, line, char int) any {
	filePath := uriToPath(uri)
	mf := findModFileUp(filepath.Dir(filePath))
	lines := strings.Split(text, "\n")
	if line < 0 || line >= len(lines) {
		return nil
	}
	curLine := strings.TrimSpace(lines[line])
	if !strings.HasPrefix(curLine, `from "`) {
		return nil
	}
	parts := strings.SplitN(curLine, `"`, 3)
	if len(parts) < 2 {
		return nil
	}
	alias := parts[1]
	if mf == nil {
		return map[string]any{
			"contents": map[string]any{
				"kind":  "markdown",
				"value": fmt.Sprintf("**GoX Import** `%s`\n\n⚠ No `_mod.gox` found in project.", alias),
			},
		}
	}
	resolved, err := mf.Resolve(alias)
	if err != nil {
		return map[string]any{
			"contents": map[string]any{
				"kind":  "markdown",
				"value": fmt.Sprintf("**GoX Import** `%s`\n\n❌ Unknown alias (available: `%s`)", alias, strings.Join(mf.AliasNames(), "`, `")),
			},
		}
	}
	items := exportedComponentsInDir(resolved)
	var names []string
	for _, it := range items {
		names = append(names, "`"+it.Label+"`")
	}
	cssFiles := cssFilesInDir(resolved)
	var cssNames []string
	for _, f := range cssFiles {
		cssNames = append(cssNames, "`"+f+"`")
	}
	var details []string
	if len(names) > 0 {
		details = append(details, "Exports: "+strings.Join(names, ", "))
	}
	if len(cssNames) > 0 {
		details = append(details, "Stylesheets: "+strings.Join(cssNames, ", "))
	}
	body := fmt.Sprintf("**GoX Module** `%s` → `%s`", alias, resolved)
	if len(details) > 0 {
		body += "\n\n" + strings.Join(details, "\n\n")
	}
	return map[string]any{
		"contents": map[string]any{
			"kind":  "markdown",
			"value": body,
		},
	}
}

func (s *Server) goxComponentDefinition(uri, text string, line, char int) any {
	filePath := uriToPath(uri)
	mf := findModFileUp(filepath.Dir(filePath))
	if mf == nil {
		return nil
	}
	lines := strings.Split(text, "\n")
	if line < 0 || line >= len(lines) {
		return nil
	}
	word := wordAt(lines[line], char)
	if word == "" {
		return nil
	}

	astFile, err := parser.Parse(text)
	if err != nil {
		return nil
	}
	quoted := quotedStringAt(lines[line], char)
	for _, imp := range astFile.GoxImports {
		targetDir, err := mf.Resolve(imp.From)
		if err != nil {
			continue
		}
		if imp.IsCSS && imp.Line-1 == line {
			for _, f := range imp.Files {
				if f == quoted || (len(imp.Files) == 1 && quoted != imp.From) {
					if fullPath, ok := resolveCSSPathInTarget(targetDir, f); ok {
						return map[string]any{
							"uri": pathToFileURI(fullPath),
							"range": lspRange{
								Start: lspPosition{Line: 0, Character: 0},
								End:   lspPosition{Line: 0, Character: 0},
							},
						}
					}
				}
			}
			continue
		}
		for _, item := range imp.Items {
			localName := item.Name
			if item.Alias != "" {
				localName = item.Alias
			}
			if word == localName || word == item.Name || (word == imp.From && !imp.IsNamed) {
				if loc := findComponentDeclInDir(targetDir, item.Name); loc != nil {
					return loc
				}
			}
		}
	}
	return nil
}

func quotedStringAt(line string, col int) string {
	for i := 0; i < len(line); i++ {
		if line[i] != '"' {
			continue
		}
		end := strings.IndexByte(line[i+1:], '"')
		if end == -1 {
			break
		}
		closeIdx := i + 1 + end
		if col >= i && col <= closeIdx {
			return line[i+1 : closeIdx]
		}
		i = closeIdx
	}
	return ""
}

func resolveCSSPathInTarget(targetPath, fileName string) (string, bool) {
	if strings.Contains(fileName, "..") || !strings.HasSuffix(strings.ToLower(fileName), ".css") {
		return "", false
	}
	info, err := os.Stat(targetPath)
	if err != nil {
		return "", false
	}
	if !info.IsDir() {
		if filepath.Base(targetPath) == fileName {
			return targetPath, true
		}
		return "", false
	}
	full := filepath.Join(targetPath, filepath.FromSlash(fileName))
	if fi, err := os.Stat(full); err == nil && !fi.IsDir() {
		return full, true
	}
	return "", false
}

func findComponentDeclInDir(dir, compName string) map[string]any {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".gox") || modfile.IsModFile(e.Name()) {
			continue
		}
		fp := filepath.Join(dir, e.Name())
		data, err := os.ReadFile(fp)
		if err != nil {
			continue
		}
		f, err := parser.Parse(string(data))
		if err != nil {
			continue
		}
		for _, c := range f.Components {
			if c.Name == compName {
				ln := c.Line - 1
				if ln < 0 {
					ln = 0
				}
				return map[string]any{
					"uri": pathToFileURI(fp),
					"range": lspRange{
						Start: lspPosition{Line: ln, Character: 0},
						End:   lspPosition{Line: ln, Character: len(c.Name)},
					},
				}
			}
		}
	}
	return nil
}

func wordAt(line string, col int) string {
	if col < 0 || col > len(line) || len(line) == 0 {
		return ""
	}
	isW := func(b byte) bool {
		return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9') || b == '_'
	}
	idx := col
	if idx == len(line) || !isW(line[idx]) {
		if idx > 0 && isW(line[idx-1]) {
			idx--
		} else {
			return ""
		}
	}
	start := idx
	for start > 0 && isW(line[start-1]) {
		start--
	}
	end := idx + 1
	for end < len(line) && isW(line[end]) {
		end++
	}
	return line[start:end]
}

func (s *Server) complete(uri string, line, char int) []completionItem {
	text := s.docs[uri]
	filePath := uriToPath(uri)
	mf := findModFileUp(filepath.Dir(filePath))

	lines := strings.Split(text, "\n")
	curLine := ""
	if line >= 0 && line < len(lines) {
		curLine = lines[line]
		if char >= 0 && char <= len(curLine) {
			curLine = curLine[:char]
		}
	}
	trimmed := strings.TrimSpace(curLine)

	// 1-2. Strictly scope `from ... use ...` lines to `_mod.gox` (never fall through to Go/GoX snippets)
	if strings.HasPrefix(trimmed, "from ") || trimmed == "from" {
		if mf == nil {
			return nil
		}
		// Inside `from "<cursor>` -> suggest _mod.gox aliases
		if strings.HasPrefix(trimmed, `from "`) && strings.Count(trimmed, `"`) == 1 {
			var items []completionItem
			for _, alias := range mf.AliasNames() {
				items = append(items, completionItem{
					Label:  alias,
					Kind:   9,
					Detail: "GoX alias -> " + mf.Aliases[alias],
				})
			}
			return items
		}
		// Inside `from "<alias>" use ...` -> resolve targetDir from _mod.gox
		if strings.HasPrefix(trimmed, `from "`) && strings.Contains(trimmed, " use") {
			parts := strings.SplitN(trimmed, `"`, 3)
			if len(parts) < 3 {
				return nil
			}
			targetDir, err := mf.Resolve(parts[1])
			if err != nil {
				return nil
			}
			afterUse := parts[2]
			if strings.Count(afterUse, `"`)%2 == 1 {
				var cssItems []completionItem
				for _, f := range cssFilesInDir(targetDir) {
					cssItems = append(cssItems, completionItem{
						Label:  f,
						Kind:   17,
						Detail: "CSS stylesheet",
					})
				}
				return cssItems
			}
			if strings.Contains(afterUse, "{") {
				if comps := exportedComponentsInDir(targetDir); len(comps) > 0 {
					return comps
				}
				var cssItems []completionItem
				for _, f := range cssFilesInDir(targetDir) {
					cssItems = append(cssItems, completionItem{
						Label:  fmt.Sprintf("%q", f),
						Kind:   17,
						Detail: "CSS stylesheet",
					})
				}
				return cssItems
			}
			items := modulesInDir(targetDir)
			if exports := exportedComponentsInDir(targetDir); len(exports) > 0 {
				items = append(items, completionItem{
					Label:            "{ ... }",
					Kind:             15,
					Detail:           "Import specific exported components",
					InsertText:       "{ $0 }",
					InsertTextFormat: 2,
				})
			}
			for _, f := range cssFilesInDir(targetDir) {
				items = append(items, completionItem{
					Label:  fmt.Sprintf("%q", f),
					Kind:   17,
					Detail: "Import CSS stylesheet",
				})
			}
			return items
		}
		// After `from "ui" ` before `use`
		if strings.Count(trimmed, `"`) >= 2 && !strings.Contains(trimmed, "use") {
			return []completionItem{
				{Label: "use", Kind: 14, Detail: "Import components or module from GoX alias"},
			}
		}
		return nil
	}

	// 3. Directives `@...`
	if strings.HasSuffix(trimmed, "@") || (strings.Contains(trimmed, "@") && !strings.Contains(trimmed, "@js") && !strings.Contains(trimmed, "@style")) {
		return []completionItem{
			{Label: "@go(...)", Kind: 15, Detail: "Embed native Go block in HTML", InsertText: "go(\n\t$0\n)", InsertTextFormat: 2},
			{Label: "@js(...)", Kind: 15, Detail: "Run browser JS (fire-and-forget)", InsertText: "js($0)", InsertTextFormat: 2},
			{Label: "@js[string](...)", Kind: 15, Detail: "Run browser JS with typed return value", InsertText: "js[${1:string}]($0)", InsertTextFormat: 2},
			{Label: "@style(...)", Kind: 15, Detail: "Embedded CSS block", InsertText: "style(\n\t$0\n)", InsertTextFormat: 2},
		}
	}

	// 4. Query `gopls` on the line-preserving shadow `.go` file
	var items []completionItem
	if client, shadowURI, doc := s.syncShadow(uri, text); client != nil {
		shadowCol := char + doc.ColDeltas[line]
		if shadowCol < 0 {
			shadowCol = 0
		}
		if goItems, err := client.Complete(shadowURI, line, shadowCol); err == nil {
			items = append(items, goItems...)
		}
	}

	// After a dot (e.g. `fmt.`, `styles.`, `styles.Colors.`), return ONLY Go completions without GoX snippet noise
	if isMemberAccessPrefix(curLine) {
		return items
	}

	// 5. Merge GoX-specific snippets & shortcuts
	items = append(items,
		completionItem{Label: "export component", Kind: 15, Detail: "Define an exported GoX component", InsertText: "export component ${1:Name}($2) {\n\treturn (\n\t\t<div>$0</div>\n\t)\n}", InsertTextFormat: 2},
		completionItem{Label: "state", Kind: 15, Detail: "Declare reactive Go state", InsertText: "state ${1:name} = ${0:value}", InsertTextFormat: 2},
		completionItem{Label: "@go(...)", Kind: 15, Detail: "Embed native Go block in HTML", InsertText: "@go(\n\t$0\n)", InsertTextFormat: 2},
		completionItem{Label: "@js(...)", Kind: 15, Detail: "Run browser JS", InsertText: "@js($0)", InsertTextFormat: 2},
		completionItem{Label: "@style(...)", Kind: 15, Detail: "Embedded CSS block", InsertText: "@style(\n\t$0\n)", InsertTextFormat: 2},
	)
	if mf != nil {
		items = append(items, completionItem{
			Label:            "from ... use { ... }",
			Kind:             15,
			Detail:           "Import GoX components via _mod.gox",
			InsertText:       "from \"${1:ui}\" use { $0 }",
			InsertTextFormat: 2,
		})
	}
	if isInsideGoImportBlock(lines, line, curLine) {
		items = append(items, completionItem{
			Label:      "govex/styles",
			Kind:       9,
			Detail:     "Flutter-inspired typed Go styling package",
			InsertText: `"govex/styles"`,
		})
	}
	return items
}

func isInsideGoImportBlock(lines []string, line int, curLine string) bool {
	if strings.HasPrefix(strings.TrimSpace(curLine), "import") {
		return true
	}
	inBlock := false
	for i := 0; i <= line && i < len(lines); i++ {
		t := strings.TrimSpace(lines[i])
		if strings.HasPrefix(t, "import") && strings.Contains(t, "(") {
			inBlock = true
			continue
		}
		if inBlock && t == ")" {
			inBlock = false
		}
	}
	return inBlock
}

func modulesInDir(dir string) []completionItem {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	seen := make(map[string]bool)
	var items []completionItem
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".gox") || modfile.IsModFile(e.Name()) {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			continue
		}
		f, err := parser.Parse(string(data))
		if err != nil || f.Module == "" || seen[f.Module] {
			continue
		}
		hasExport := false
		for _, c := range f.Components {
			if c.Exported {
				hasExport = true
				break
			}
		}
		if !hasExport {
			continue
		}
		seen[f.Module] = true
		items = append(items, completionItem{
			Label:  f.Module,
			Kind:   9,
			Detail: fmt.Sprintf("GoX module (mod %s)", f.Module),
		})
	}
	return items
}

func isMemberAccessPrefix(curLine string) bool {
	trimmed := strings.TrimRight(curLine, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_")
	return strings.HasSuffix(trimmed, ".")
}

func cssFilesInDir(dir string) []string {
	info, err := os.Stat(dir)
	if err != nil {
		return nil
	}
	if !info.IsDir() {
		if strings.HasSuffix(strings.ToLower(dir), ".css") {
			return []string{filepath.Base(dir)}
		}
		return nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var files []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(strings.ToLower(e.Name()), ".css") {
			files = append(files, e.Name())
		}
	}
	sort.Strings(files)
	return files
}

func exportedComponentsInDir(dir string) []completionItem {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var items []completionItem
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".gox") || modfile.IsModFile(e.Name()) {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			continue
		}
		f, err := parser.Parse(string(data))
		if err != nil {
			continue
		}
		for _, c := range f.Components {
			if c.Exported {
				items = append(items, completionItem{
					Label:  c.Name,
					Kind:   7,
					Detail: fmt.Sprintf("component from %s (mod %s)", e.Name(), f.Module),
				})
			}
		}
	}
	return items
}

func findModFileUp(startDir string) *modfile.ModFile {
	if startDir == "" {
		return nil
	}
	dir, err := filepath.Abs(startDir)
	if err != nil {
		return nil
	}
	for {
		if mf, err := modfile.Load(dir); err == nil {
			return mf
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return nil
		}
		dir = parent
	}
}

func uriToPath(uri string) string {
	return uriToPathForOS(uri, runtime.GOOS)
}

func uriToPathForOS(uri, goos string) string {
	if strings.HasPrefix(uri, "file://") {
		norm := uri
		if goos == "windows" {
			norm = "file://" + strings.ReplaceAll(strings.TrimPrefix(uri, "file://"), "\\", "/")
		}
		if u, err := url.Parse(norm); err == nil {
			p := u.Path
			if u.Host != "" && len(u.Host) == 2 && u.Host[1] == ':' {
				p = u.Host + p
			} else if len(p) >= 3 && p[0] == '/' && p[2] == ':' {
				p = p[1:]
			}
			if goos == "windows" {
				return strings.ReplaceAll(p, "/", "\\")
			}
			return filepath.FromSlash(p)
		}
	}
	return uri
}

func extractLineFromErr(msg string) int {
	if idx := strings.Index(msg, "line "); idx != -1 {
		rest := msg[idx+5:]
		end := 0
		for end < len(rest) && rest[end] >= '0' && rest[end] <= '9' {
			end++
		}
		if n, err := strconv.Atoi(rest[:end]); err == nil && n > 0 {
			return n
		}
	}
	return 1
}

// typecheckGoInProject compiles the project's .gox workspace and maps any Go compiler type errors
// back to the corresponding line in the open .gox file.
func typecheckGoInProject(filePath, goxText string) diag.List {
	projDir := findProjectRoot(filepath.Dir(filePath))
	if projDir == "" {
		return nil
	}
	b, err := cli.NewBuilder(projDir)
	if err != nil {
		return nil
	}
	if _, _, _, err := b.CompileGox(); err != nil {
		return nil
	}

	buildDir := b.ProjectDir
	if !b.HasCustomMain {
		// Ensure .gox/go.mod and .gox/main.go exist by running a dry build check
		if _, err := b.Build(os.DevNull, true); err != nil {
			return parseGoCompilerErrors(err.Error(), filePath, goxText, b.GenDir)
		}
		return nil
	}

	cmd := exec.Command("go", "build", "-o", os.DevNull, ".")
	cmd.Dir = buildDir
	out, err := cmd.CombinedOutput()
	if err == nil {
		return nil
	}
	return parseGoCompilerErrors(string(out), filePath, goxText, b.GenDir)
}

func findProjectRoot(startDir string) string {
	dir, err := filepath.Abs(startDir)
	if err != nil {
		return ""
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "core", "App.gox")); err == nil {
			return dir
		}
		if _, err := os.Stat(filepath.Join(dir, modfile.FileName)); err == nil {
			return dir
		}
		if _, err := os.Stat(filepath.Join(dir, modfile.AltFileName)); err == nil {
			return dir
		}
		if _, err := os.Stat(filepath.Join(dir, "main.go")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

// parseGoCompilerErrors parses lines like `gen/App/app_gox.go:28:12: error.Sprintf undefined ...`
// and maps the generated Go line back to the matching line in the user's .gox file.
func parseGoCompilerErrors(output, goxFilePath, goxText, genDir string) diag.List {
	base := strings.ToLower(strings.TrimSuffix(filepath.Base(goxFilePath), ".gox")) + "_gox.go"
	goxLines := strings.Split(goxText, "\n")

	var out diag.List
	for _, rawLine := range strings.Split(output, "\n") {
		line := strings.TrimSpace(rawLine)
		if !strings.Contains(line, base+":") {
			continue
		}
		// Format: <relpath>:<line>:<col>: <message>
		parts := strings.SplitN(line, ":", 4)
		if len(parts) < 4 {
			continue
		}
		genLineNum, err := strconv.Atoi(parts[1])
		if err != nil {
			continue
		}
		msg := strings.TrimSpace(parts[3])

		// Try to read the generated file to locate the exact matching source line in .gox
		genFile := filepath.Join(filepath.Dir(genDir), parts[0])
		if _, statErr := os.Stat(genFile); statErr != nil {
			genFile = filepath.Join(genDir, strings.TrimPrefix(parts[0], "gen/"))
		}
		mappedLine := mapGenLineToGoxLine(genFile, genLineNum, goxLines)
		out = append(out, diag.Diagnostic{
			File:     filepath.Base(goxFilePath),
			Line:     mappedLine,
			Col:      1,
			Code:     "GO",
			Severity: diag.Error,
			Message:  msg,
		})
	}
	return out
}

func mapGenLineToGoxLine(genFile string, genLineNum int, goxLines []string) int {
	data, err := os.ReadFile(genFile)
	if err != nil {
		return 1
	}
	genLines := strings.Split(string(data), "\n")
	if genLineNum < 1 || genLineNum > len(genLines) {
		return 1
	}
	needle := strings.TrimSpace(genLines[genLineNum-1])
	if needle == "" {
		return 1
	}
	for i, gl := range goxLines {
		if strings.TrimSpace(gl) == needle {
			return i + 1
		}
	}
	// Fallback: partial match (e.g. rewritten import path `"github.com/.../pkg/styles"`)
	for i, gl := range goxLines {
		if strings.Contains(needle, "pkg/styles") && strings.Contains(gl, "styles") {
			return i + 1
		}
		if len(needle) > 6 && strings.Contains(gl, needle[:min(len(needle), 16)]) {
			return i + 1
		}
	}
	return 1
}

// --- JSON-RPC 2.0 framing ---

func (s *Server) readMessage() ([]byte, error) {
	contentLen := -1
	for {
		line, err := s.in.ReadString('\n')
		if err != nil {
			return nil, err
		}
		line = strings.TrimRight(line, "\r\n")
		if line == "" {
			break
		}
		if strings.HasPrefix(strings.ToLower(line), "content-length:") {
			val := strings.TrimSpace(line[len("content-length:"):])
			if n, err := strconv.Atoi(val); err == nil {
				contentLen = n
			}
		}
	}
	if contentLen < 0 {
		return nil, errors.New("lsp: missing Content-Length header")
	}
	body := make([]byte, contentLen)
	if _, err := io.ReadFull(s.in, body); err != nil {
		return nil, err
	}
	return body, nil
}

func (s *Server) sendResponse(id json.RawMessage, result any) {
	s.writeJSON(map[string]any{
		"jsonrpc": "2.0",
		"id":      id,
		"result":  result,
	})
}

func (s *Server) sendNotification(method string, params any) {
	s.writeJSON(map[string]any{
		"jsonrpc": "2.0",
		"method":  method,
		"params":  params,
	})
}

func (s *Server) writeJSON(v any) {
	data, err := json.Marshal(v)
	if err != nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	fmt.Fprintf(s.out, "Content-Length: %d\r\n\r\n%s", len(data), data)
}
