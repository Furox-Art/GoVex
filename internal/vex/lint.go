package vex

import (
	"fmt"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/newoxanamerym/GoVex/internal/diag"
	"github.com/newoxanamerym/GoVex/internal/parser"
)

// Lint inspects a parsed .gox AST for non-fatal warnings (such as W033: stale derived state).
func Lint(file *parser.File, opts Options) diag.List {
	if file == nil {
		return nil
	}
	var warnings diag.List
	fileName := diagFileName(file, opts)

	for _, comp := range file.Components {
		if (len(comp.States) == 0 && len(comp.Derived) == 0) || comp.GoLogic == "" {
			continue
		}

		reactiveNames := make(map[string]bool, len(comp.States)+len(comp.Derived))
		for _, st := range comp.States {
			reactiveNames[st.Name] = true
		}
		for _, d := range comp.Derived {
			reactiveNames[d.Name] = true
		}

		lines := strings.Split(comp.GoLogic, "\n")
		braceDepth := 0
		for i, line := range lines {
			if braceDepth == 0 {
				trimmed := strings.TrimSpace(line)
				if shouldCheckStaleDecl(trimmed) {
					if varName, rhs, ok := extractTopLevelVarDecl(trimmed); ok {
						cleanRHS := stripGoStringsAndComments(rhs)
						if referencesAnyIdent(cleanRHS, reactiveNames) {
							lineNum := comp.Line
							if comp.GoLogicLine > 0 {
								lineNum = comp.GoLogicLine + i
							}
							warnings = append(warnings, diag.Diagnostic{
								File:     fileName,
								Line:     lineNum,
								Code:     "W033",
								Severity: diag.Warning,
								Message:  fmt.Sprintf("variable %q reads reactive state during mount only and will not update on re-render", varName),
								Hints:    []string{fmt.Sprintf("use `derived %s = %s` to recompute automatically on every render", varName, strings.TrimSpace(rhs))},
							})
						}
					}
				}
			}
			braceDepth += countNetBraces(line)
		}
	}

	return warnings
}

func diagFileName(file *parser.File, opts Options) string {
	if opts.SourceFile != "" {
		return filepath.Base(opts.SourceFile)
	}
	return file.Module + ".gox"
}

func shouldCheckStaleDecl(trimmed string) bool {
	if trimmed == "" || strings.HasPrefix(trimmed, "//") || strings.HasPrefix(trimmed, "/*") {
		return false
	}
	for _, kw := range []string{"if ", "for ", "switch ", "select ", "return", "type ", "const ", "func ", "defer ", "go "} {
		if strings.HasPrefix(trimmed, kw) {
			return false
		}
	}
	return true
}

func extractTopLevelVarDecl(trimmed string) (string, string, bool) {
	if strings.HasPrefix(trimmed, "var ") {
		rest := strings.TrimSpace(strings.TrimPrefix(trimmed, "var "))
		eqIdx := strings.IndexByte(rest, '=')
		if eqIdx == -1 {
			return "", "", false
		}
		lhs := strings.TrimSpace(rest[:eqIdx])
		if strings.Contains(lhs, ",") {
			return "", "", false
		}
		fields := strings.Fields(lhs)
		if len(fields) == 0 || !isPlainIdent(fields[0]) {
			return "", "", false
		}
		rhs := strings.TrimSpace(rest[eqIdx+1:])
		if rhs == "" || strings.HasPrefix(rhs, "func(") || strings.HasPrefix(rhs, "func ") {
			return "", "", false
		}
		return fields[0], rhs, true
	}

	if idx := strings.Index(trimmed, ":="); idx != -1 {
		lhs := strings.TrimSpace(trimmed[:idx])
		if !isPlainIdent(lhs) {
			return "", "", false
		}
		rhs := strings.TrimSpace(trimmed[idx+2:])
		if rhs == "" || strings.HasPrefix(rhs, "func(") || strings.HasPrefix(rhs, "func ") {
			return "", "", false
		}
		return lhs, rhs, true
	}

	return "", "", false
}

func isPlainIdent(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if i == 0 && unicode.IsDigit(rune(ch)) {
			return false
		}
		if !isIdentChar(ch) {
			return false
		}
	}
	return true
}

func stripGoStringsAndComments(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	inStr := byte(0)
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if inStr != 0 {
			if ch == '\\' && inStr != '`' {
				i++
				continue
			}
			if ch == inStr {
				inStr = 0
				b.WriteByte(' ')
			}
			continue
		}
		if ch == '/' && i+1 < len(s) && s[i+1] == '/' {
			break
		}
		if ch == '"' || ch == '\'' || ch == '`' {
			inStr = ch
			b.WriteByte(' ')
			continue
		}
		b.WriteByte(ch)
	}
	return b.String()
}
