package modfile

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"
)

const (
	FileName    = "_mod.gox"
	AltFileName = "_mods.gox"
)

// IsModFile returns true if baseName is `_mod.gox` or `_mods.gox`.
func IsModFile(baseName string) bool {
	return baseName == FileName || baseName == AltFileName
}

// ModFile represents a parsed _mod.gox / _mods.gox configuration file.
type ModFile struct {
	RootDir string
	Aliases map[string]string
}

// Load reads and parses _mod.gox (or _mods.gox) from the given directory.
func Load(dir string) (*ModFile, error) {
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf("modfile: resolve dir: %w", err)
	}
	path := filepath.Join(absDir, FileName)
	data, err := os.ReadFile(path)
	if err != nil {
		altPath := filepath.Join(absDir, AltFileName)
		data, err = os.ReadFile(altPath)
		if err != nil {
			return nil, fmt.Errorf("modfile: read %s: %w", path, err)
		}
		path = altPath
	}
	mf, err := Parse(string(data))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	mf.RootDir = absDir
	return mf, nil
}

// Parse parses the contents of a _mod.gox file.
func Parse(src string) (*ModFile, error) {
	p := &modParser{src: src, line: 1}
	mf := &ModFile{
		Aliases: make(map[string]string),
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

	for {
		p.skipWhitespaceAndComments()
		if p.eof() {
			return nil, p.errf("unterminated 'map' block: missing '}'")
		}
		if p.consume('}') {
			break
		}

		alias := p.readIdent()
		if alias == "" {
			return nil, p.errf("expected alias identifier in map block")
		}
		p.skipWhitespaceAndComments()
		if !p.consumeString("->") {
			return nil, p.errf("expected '->' after alias %q", alias)
		}
		p.skipWhitespaceAndComments()
		target, err := p.readQuotedString()
		if err != nil {
			return nil, err
		}

		if _, exists := mf.Aliases[alias]; exists {
			return nil, p.errf("duplicate alias %q", alias)
		}
		mf.Aliases[alias] = target

		// Optional trailing comma or semicolon
		p.skipWhitespaceAndComments()
		p.consume(',')
		p.consume(';')
	}

	p.skipWhitespaceAndComments()
	if !p.eof() {
		return nil, p.errf("unexpected trailing content after 'map' block")
	}

	return mf, nil
}

// Resolve resolves a GoX import path (e.g. "ui" or "ui/forms") using the declared aliases.
// If RootDir is set, returns a clean path joined with RootDir; otherwise returns a clean relative path.
func (m *ModFile) Resolve(importPath string) (string, error) {
	if importPath == "" {
		return "", fmt.Errorf("modfile: empty import path")
	}

	// Relative paths bypass alias lookup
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
		return "", fmt.Errorf("modfile: unknown alias %q in import %q", alias, importPath)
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

type modParser struct {
	src  string
	pos  int
	line int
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
	return fmt.Errorf("line %d: %s", p.line, fmt.Sprintf(format, args...))
}
