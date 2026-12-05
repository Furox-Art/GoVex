package modfile

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"

	"github.com/newoxanamerym/GoVex/internal/diag"
)

const (
	FileName    = "_mod.gox"
	AltFileName = "_mods.gox"
)

// IsModFile returns true if baseName is `_mod.gox` or `_mods.gox`.
func IsModFile(baseName string) bool {
	return baseName == FileName || baseName == AltFileName
}

// Entry holds metadata and source location for a single alias mapping in _mod.gox.
type Entry struct {
	Alias     string
	Target    string
	Line      int
	Col       int
	TargetCol int
}

// ModFile represents a parsed _mod.gox / _mods.gox configuration file.
type ModFile struct {
	FileName string
	RootDir  string
	Aliases  map[string]string
	Entries  []Entry
	Warnings diag.List
}

var reservedGoXKeys = map[string]string{
	"styles":  "govex/styles",
	"runtime": "govex/runtime",
	"server":  "govex/server",
	"gox":     "gox",
	"govex":   "govex",
}

var reservedGoStdlib = map[string]bool{
	"bufio": true, "bytes": true, "context": true, "crypto": true,
	"database": true, "embed": true, "encoding": true, "errors": true,
	"flag": true, "fmt": true, "html": true, "http": true,
	"io": true, "json": true, "log": true, "math": true,
	"mime": true, "net": true, "os": true, "path": true,
	"reflect": true, "regexp": true, "sort": true, "strconv": true,
	"strings": true, "sync": true, "syscall": true, "testing": true,
	"text": true, "time": true, "unicode": true,
}

// Load reads, parses, and validates _mod.gox (or _mods.gox) from the given directory.
func Load(dir string) (*ModFile, error) {
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf("modfile: resolve dir: %w", err)
	}
	fileName := FileName
	path := filepath.Join(absDir, FileName)
	data, err := os.ReadFile(path)
	if err != nil {
		fileName = AltFileName
		altPath := filepath.Join(absDir, AltFileName)
		data, err = os.ReadFile(altPath)
		if err != nil {
			return nil, fmt.Errorf("modfile: read %s: %w", path, err)
		}
	}
	mf, err := ParseWithName(fileName, string(data))
	if err != nil {
		return nil, err
	}
	mf.RootDir = absDir
	if diags := mf.ValidatePaths(); diags.HasErrors() {
		return nil, diags
	} else {
		mf.Warnings = append(mf.Warnings, diags.Warnings()...)
	}
	return mf, nil
}

// Parse parses the contents of a _mod.gox file and validates alias keys (E010-E013).
func Parse(src string) (*ModFile, error) {
	return ParseWithName(FileName, src)
}

// ParseWithName parses a _mod.gox file using fileName for diagnostic locations.
func ParseWithName(fileName, src string) (*ModFile, error) {
	p := &modParser{file: fileName, src: src, line: 1, col: 1}
	mf := &ModFile{
		FileName: fileName,
		Aliases:  make(map[string]string),
	}

	p.skipWhitespaceAndComments()
	if p.eof() {
		return mf, nil
	}

	kw := p.readIdent()
	if kw != "map" {
		return nil, p.errf("expected 'map' block, got %q", kw)
	}
	p.skipWhitespaceAndComments()
	if !p.consume('{') {
		return nil, p.errf("expected '{' after 'map'")
	}

	var errs diag.List
	definedLine := make(map[string]int)

	for {
		p.skipWhitespaceAndComments()
		if p.eof() {
			return nil, p.errf("unterminated 'map' block: missing '}'")
		}
		if p.consume('}') {
			break
		}

		aliasLine, aliasCol := p.line, p.col
		alias := p.readIdent()
		if alias == "" {
			return nil, p.errf("expected alias identifier in map block")
		}
		p.skipWhitespaceAndComments()
		if !p.consumeString("->") {
			return nil, p.errf("expected '->' after alias %q", alias)
		}
		p.skipWhitespaceAndComments()
		targetCol := p.col
		target, err := p.readQuotedString()
		if err != nil {
			return nil, err
		}

		// Rule 2: Key validation (E010, E011, E012, E013)
		if prevLine, dup := definedLine[alias]; dup {
			errs = append(errs, diag.Diagnostic{
				File:     fileName,
				Line:     aliasLine,
				Col:      aliasCol,
				Code:     "E013",
				Severity: diag.Error,
				Message:  fmt.Sprintf("duplicate alias %q (already defined at line %d)", alias, prevLine),
			})
		} else if pkg, reserved := reservedGoXKeys[alias]; reserved {
			hint := fmt.Sprintf("rename it, e.g. %q", suggestNonReserved(alias))
			errs = append(errs, diag.Diagnostic{
				File:     fileName,
				Line:     aliasLine,
				Col:      aliasCol,
				Code:     "E010",
				Severity: diag.Error,
				Message:  fmt.Sprintf("reserved alias %q (conflicts with %s)", alias, pkg),
				Hints:    []string{hint},
			})
		} else if reservedGoStdlib[alias] {
			errs = append(errs, diag.Diagnostic{
				File:     fileName,
				Line:     aliasLine,
				Col:      aliasCol,
				Code:     "E011",
				Severity: diag.Error,
				Message:  fmt.Sprintf("reserved alias %q (Go standard library package)", alias),
			})
		} else if alias != strings.ToLower(alias) {
			errs = append(errs, diag.Diagnostic{
				File:     fileName,
				Line:     aliasLine,
				Col:      aliasCol,
				Code:     "E012",
				Severity: diag.Error,
				Message:  fmt.Sprintf("invalid alias %q: lowercase expected (%q)", alias, strings.ToLower(alias)),
			})
		} else {
			definedLine[alias] = aliasLine
			mf.Aliases[alias] = target
		}

		mf.Entries = append(mf.Entries, Entry{
			Alias:     alias,
			Target:    target,
			Line:      aliasLine,
			Col:       aliasCol,
			TargetCol: targetCol,
		})

		p.skipWhitespaceAndComments()
		p.consume(',')
		p.consume(';')
	}

	p.skipWhitespaceAndComments()
	if !p.eof() {
		return nil, p.errf("unexpected trailing content after 'map' block")
	}

	if errs.HasErrors() {
		return nil, errs
	}
	return mf, nil
}

// ValidatePaths enforces Rule 3 (E020, E021, W022) against mf.RootDir.
func (m *ModFile) ValidatePaths() diag.List {
	var out diag.List
	if m.RootDir == "" {
		return out
	}

	absRoot, err := filepath.Abs(m.RootDir)
	if err != nil {
		return out
	}

	seenTargets := make(map[string]string) // clean abs target -> first alias

	for _, e := range m.Entries {
		// E021: Absolute path forbidden
		if filepath.IsAbs(e.Target) {
			out = append(out, diag.Diagnostic{
				File:     m.FileName,
				Line:     e.Line,
				Col:      e.TargetCol,
				Code:     "E021",
				Severity: diag.Error,
				Message:  fmt.Sprintf("absolute path is forbidden: %s", e.Target),
			})
			continue
		}

		joined := filepath.Clean(filepath.Join(absRoot, e.Target))
		rel, relErr := filepath.Rel(absRoot, joined)
		// E021: Escapes project root
		if relErr != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			out = append(out, diag.Diagnostic{
				File:     m.FileName,
				Line:     e.Line,
				Col:      e.TargetCol,
				Code:     "E021",
				Severity: diag.Error,
				Message:  fmt.Sprintf("path escapes project root: %s", e.Target),
			})
			continue
		}

		// E020: Target must exist
		if _, statErr := os.Stat(joined); statErr != nil {
			out = append(out, diag.Diagnostic{
				File:     m.FileName,
				Line:     e.Line,
				Col:      e.TargetCol,
				Code:     "E020",
				Severity: diag.Error,
				Message:  fmt.Sprintf("target not found: %s", e.Target),
			})
			continue
		}

		// W022: Two aliases pointing to the exact same path
		if prevAlias, dup := seenTargets[joined]; dup {
			out = append(out, diag.Diagnostic{
				File:     m.FileName,
				Line:     e.Line,
				Col:      e.TargetCol,
				Code:     "W022",
				Severity: diag.Warning,
				Message:  fmt.Sprintf("%q and %q point to the same path (%s)", e.Alias, prevAlias, e.Target),
			})
		} else {
			seenTargets[joined] = e.Alias
		}
	}

	return out
}

// AliasNames returns all declared alias keys sorted alphabetically.
func (m *ModFile) AliasNames() []string {
	names := make([]string, 0, len(m.Aliases))
	for k := range m.Aliases {
		names = append(names, k)
	}
	sort.Strings(names)
	return names
}

// EntryFor returns the Entry for a given alias if it exists.
func (m *ModFile) EntryFor(alias string) (Entry, bool) {
	for _, e := range m.Entries {
		if e.Alias == alias {
			return e, true
		}
	}
	return Entry{}, false
}

// Resolve resolves a GoX import path (e.g. "ui" or "ui/forms") using the declared aliases.
func (m *ModFile) Resolve(importPath string) (string, error) {
	if importPath == "" {
		return "", fmt.Errorf("modfile: empty import path")
	}

	if strings.HasPrefix(importPath, "./") || strings.HasPrefix(importPath, "../") {
		if m.RootDir != "" {
			return filepath.Join(m.RootDir, importPath), nil
		}
		return filepath.Clean(importPath), nil
	}

	parts := strings.SplitN(importPath, "/", 2)
	alias := parts[0]
	target, ok := m.Aliases[alias]
	if !ok {
		return "", fmt.Errorf("unknown alias %q in %s", alias, m.FileName)
	}

	resolved := target
	if len(parts) == 2 && parts[1] != "" {
		resolved = filepath.Join(target, parts[1])
	} else {
		resolved = filepath.Clean(target)
	}

	if m.RootDir != "" && !filepath.IsAbs(resolved) {
		return filepath.Join(m.RootDir, resolved), nil
	}
	return resolved, nil
}

func suggestNonReserved(alias string) string {
	switch alias {
	case "styles":
		return "css"
	case "runtime":
		return "rt"
	case "server":
		return "srv"
	default:
		return "app_" + alias
	}
}

type modParser struct {
	file string
	src  string
	pos  int
	line int
	col  int
}

func (p *modParser) eof() bool {
	return p.pos >= len(p.src)
}

func (p *modParser) peek() byte {
	if p.eof() {
		return 0
	}
	return p.src[p.pos]
}

func (p *modParser) advance() byte {
	ch := p.src[p.pos]
	p.pos++
	if ch == '\n' {
		p.line++
		p.col = 1
	} else {
		p.col++
	}
	return ch
}

func (p *modParser) consume(ch byte) bool {
	if !p.eof() && p.src[p.pos] == ch {
		p.advance()
		return true
	}
	return false
}

func (p *modParser) consumeString(s string) bool {
	if strings.HasPrefix(p.src[p.pos:], s) {
		for i := 0; i < len(s); i++ {
			p.advance()
		}
		return true
	}
	return false
}

func (p *modParser) skipWhitespaceAndComments() {
	for !p.eof() {
		ch := p.peek()
		if unicode.IsSpace(rune(ch)) {
			p.advance()
			continue
		}
		if strings.HasPrefix(p.src[p.pos:], "//") {
			for !p.eof() && p.peek() != '\n' {
				p.advance()
			}
			continue
		}
		if strings.HasPrefix(p.src[p.pos:], "/*") {
			p.advance()
			p.advance()
			for !p.eof() && !strings.HasPrefix(p.src[p.pos:], "*/") {
				p.advance()
			}
			if !p.eof() {
				p.advance()
				p.advance()
			}
			continue
		}
		break
	}
}

func (p *modParser) readIdent() string {
	start := p.pos
	for !p.eof() {
		r := rune(p.peek())
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '-' {
			p.advance()
		} else {
			break
		}
	}
	return p.src[start:p.pos]
}

func (p *modParser) readQuotedString() (string, error) {
	if !p.consume('"') {
		return "", p.errf("expected quoted string")
	}
	var b strings.Builder
	for !p.eof() {
		ch := p.advance()
		if ch == '"' {
			return b.String(), nil
		}
		if ch == '\\' && !p.eof() {
			next := p.advance()
			b.WriteByte(next)
			continue
		}
		if ch == '\n' {
			return "", p.errf("unterminated string literal")
		}
		b.WriteByte(ch)
	}
	return "", p.errf("unterminated string literal")
}

func (p *modParser) errf(format string, args ...any) error {
	return fmt.Errorf("%s:%d:%d: %s", p.file, p.line, p.col, fmt.Sprintf(format, args...))
}
