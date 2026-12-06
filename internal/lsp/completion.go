package lsp

import (
	"fmt"
	"path/filepath"
	"strings"
)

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
		completionItem{Label: "derived", Kind: 15, Detail: "Declare render-recomputed derived value", InsertText: "derived ${1:name} = ${0:expr}", InsertTextFormat: 2},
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

func isMemberAccessPrefix(curLine string) bool {
	trimmed := strings.TrimRight(curLine, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_")
	return strings.HasSuffix(trimmed, ".")
}
