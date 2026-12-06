package parser

import (
	"fmt"
	"strings"
)

func (p *parser) parseComponent(exported bool) (*Component, error) {
	line := p.line
	p.readIdent() // consume "component"
	p.skipWhitespaceAndComments()

	name := p.readIdent()
	if name == "" {
		return nil, p.errf("expected component name")
	}
	p.skipWhitespaceAndComments()

	params, err := p.parseParams()
	if err != nil {
		return nil, err
	}
	p.skipWhitespaceAndComments()

	if !p.consume('{') {
		return nil, p.errf("expected '{' to start component %q body", name)
	}

	comp := &Component{
		Exported: exported,
		Name:     name,
		Params:   params,
		Line:     line,
	}
	prevComp := p.activeComp
	p.activeComp = comp
	defer func() { p.activeComp = prevComp }()

	if err := p.parseComponentBody(comp); err != nil {
		return nil, err
	}

	if comp.View == nil {
		return nil, p.errf("component %q is missing a required 'return (...)' HTML view", name)
	}

	return comp, nil
}

func (p *parser) parseParams() ([]Param, error) {
	if !p.consume('(') {
		return nil, p.errf("expected '(' for component parameters")
	}
	raw := p.readUntilMatching('(', ')')
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}

	parts := splitTopLevel(raw, ',')
	var params []Param
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		fields := strings.Fields(part)
		if len(fields) < 2 {
			// Handles grouped params like `a, b int` by deferring type resolution
			params = append(params, Param{Name: fields[0]})
		} else {
			params = append(params, Param{
				Name: fields[0],
				Type: strings.Join(fields[1:], " "),
			})
		}
	}
	// Back-propagate types for grouped params like `(a, b int)`
	for i := len(params) - 2; i >= 0; i-- {
		if params[i].Type == "" {
			params[i].Type = params[i+1].Type
		}
	}
	return params, nil
}

func (p *parser) parseComponentBody(comp *Component) error {
	var goBuf strings.Builder
	depth := 0

	for !p.eof() {
		ch := p.peek()

		// Handle comments (preserve in GoLogic)
		if strings.HasPrefix(p.src[p.pos:], "//") {
			start := p.pos
			for !p.eof() && p.peek() != '\n' {
				p.advance()
			}
			goBuf.WriteString(p.src[start:p.pos])
			continue
		}
		if strings.HasPrefix(p.src[p.pos:], "/*") {
			start := p.pos
			p.advance()
			p.advance()
			for !p.eof() && !strings.HasPrefix(p.src[p.pos:], "*/") {
				p.advance()
			}
			if !p.eof() {
				p.advance()
				p.advance()
			}
			goBuf.WriteString(p.src[start:p.pos])
			continue
		}

		// Handle string/rune literals so braces/keywords inside them are ignored
		if ch == '"' || ch == '\'' || ch == '`' {
			lit, err := p.readRawGoLiteral()
			if err != nil {
				return err
			}
			goBuf.WriteString(lit)
			continue
		}

		// End of component body
		if ch == '}' {
			if depth == 0 {
				p.advance()
				comp.GoLogic = strings.TrimSpace(goBuf.String())
				return nil
			}
			depth--
			goBuf.WriteByte(p.advance())
			continue
		}

		if ch == '{' {
			depth++
			goBuf.WriteByte(p.advance())
			continue
		}

		// Detect @style(...) inside component body
		if ch == '@' && strings.HasPrefix(p.src[p.pos:], "@style") {
			sb, err := p.parseStyleBlock()
			if err != nil {
				return err
			}
			comp.Styles = append(comp.Styles, sb)
			continue
		}

		// Detect @js(...) or @js[Type](...)
		if ch == '@' && strings.HasPrefix(p.src[p.pos:], "@js") {
			hasReturn := looksLikeAssignmentBefore(goBuf.String())
			jsCall, err := p.parseJSCall(hasReturn, false)
			if err != nil {
				return err
			}
			comp.JSCalls = append(comp.JSCalls, jsCall)
			fmt.Fprintf(&goBuf, "__gox_js_%d__", jsCall.ID)
			continue
		}

		// Detect keywords at identifier boundary
		if isIdentStart(ch) {
			wordStart := p.pos
			word := p.readIdent()

			// Top-level `state name [type] = expr`
			if depth == 0 && word == "state" && p.peekIsHorizontalSpace() {
				st, err := p.parseStateDecl()
				if err != nil {
					return err
				}
				comp.States = append(comp.States, st)
				continue
			}

			// `return (<jsx>)` or `return <jsx>`
			if word == "return" {
				savedPos, savedLine := p.pos, p.line
				p.skipWhitespaceAndComments()

				if p.peek() == '<' {
					node, err := p.parseElement()
					if err != nil {
						return err
					}
					if depth == 0 {
						comp.View = node
					} else {
						p.nextEarlyID++
						er := EarlyReturn{ID: p.nextEarlyID, View: node, Line: savedLine}
						comp.EarlyReturns = append(comp.EarlyReturns, er)
						fmt.Fprintf(&goBuf, "return __gox_early_%d__", er.ID)
					}
					continue
				}

				if p.peek() == '(' {
					parenPos, parenLine := p.pos, p.line
					p.advance() // consume '('
					p.skipWhitespaceAndComments()
					if p.peek() == '<' {
						node, err := p.parseElement()
						if err != nil {
							return err
						}
						p.skipWhitespaceAndComments()
						if !p.consume(')') {
							return p.errf("expected ')' to close return view")
						}
						if depth == 0 {
							comp.View = node
						} else {
							p.nextEarlyID++
							er := EarlyReturn{ID: p.nextEarlyID, View: node, Line: parenLine}
							comp.EarlyReturns = append(comp.EarlyReturns, er)
							fmt.Fprintf(&goBuf, "return __gox_early_%d__", er.ID)
						}
						continue
					}
					// Not a JSX return, restore
					p.pos, p.line = parenPos, parenLine
				}

				// Plain Go `return`
				p.pos, p.line = savedPos, savedLine
				goBuf.WriteString(p.src[wordStart:p.pos])
				continue
			}

			goBuf.WriteString(word)
			continue
		}

		goBuf.WriteByte(p.advance())
	}

	return p.errf("unterminated component %q body: missing '}'", comp.Name)
}

func (p *parser) parseStateDecl() (StateDecl, error) {
	line := p.line
	p.skipHorizontalSpace()
	name := p.readIdent()
	if name == "" {
		return StateDecl{}, p.errf("expected variable name after 'state'")
	}
	p.skipHorizontalSpace()

	// Optional type before '='
	var typ strings.Builder
	for !p.eof() && p.peek() != '=' && p.peek() != '\n' {
		typ.WriteByte(p.advance())
	}
	if !p.consume('=') {
		return StateDecl{}, p.errf("expected '=' in state declaration %q", name)
	}
	p.skipHorizontalSpace()

	initExpr := p.readLineExpr()
	return StateDecl{
		Name: name,
		Type: strings.TrimSpace(typ.String()),
		Init: strings.TrimSpace(initExpr),
		Line: line,
	}, nil
}

// parseStyleBlock parses `@style(...)`.
func (p *parser) parseStyleBlock() (StyleBlock, error) {
	line := p.line
	if !p.consumeString("@style") {
		return StyleBlock{}, p.errf("expected '@style'")
	}
	p.skipHorizontalSpace()
	if !p.consume('(') {
		return StyleBlock{}, p.errf("expected '(' after '@style'")
	}
	css := strings.TrimSpace(p.readUntilMatching('(', ')'))
	return StyleBlock{
		CSS:  css,
		Line: line,
	}, nil
}

// parseJSCall parses `@js(...)` or `@js[ReturnType](...)`.
func (p *parser) parseJSCall(hasReturn bool, inlineClient bool) (JSCall, error) {
	line := p.line
	if !p.consumeString("@js") {
		return JSCall{}, p.errf("expected '@js'")
	}

	returnType := ""
	if p.consume('[') {
		returnType = strings.TrimSpace(p.readUntilMatching('[', ']'))
		if returnType != "" {
			hasReturn = true
		}
	}

	if !p.consume('(') {
		return JSCall{}, p.errf("expected '(' after '@js'")
	}
	code := strings.TrimSpace(p.readUntilMatching('(', ')'))
	vars := extractDollarVars(code)

	p.nextJSID++
	return JSCall{
		ID:           p.nextJSID,
		ReturnType:   returnType,
		Code:         code,
		InjectedVars: vars,
		HasReturn:    hasReturn,
		InlineClient: inlineClient,
		Line:         line,
	}, nil
}

// extractDollarVars finds Go variable/expression injections like `$title`, `$err.Error()` inside JS code,
// ignoring `$` inside JS string literals.
func extractDollarVars(js string) []string {
	var vars []string
	seen := make(map[string]bool)

	for i := 0; i < len(js); i++ {
		ch := js[i]
		// Skip JS string literals
		if ch == '"' || ch == '\'' || ch == '`' {
			quote := ch
			i++
			for i < len(js) {
				if js[i] == '\\' {
					i += 2
					continue
				}
				if js[i] == quote {
					break
				}
				i++
			}
			continue
		}

		if ch == '$' && i+1 < len(js) && isIdentStart(js[i+1]) {
			start := i + 1
			j := start
			for j < len(js) {
				if isIdentPart(js[j]) || js[j] == '.' {
					j++
					continue
				}
				// Support simple zero-arg method calls like $err.Error()
				if js[j] == '(' && j+1 < len(js) && js[j+1] == ')' {
					j += 2
					continue
				}
				break
			}
			expr := js[start:j]
			if expr != "" && !seen[expr] {
				seen[expr] = true
				vars = append(vars, expr)
			}
			i = j - 1
		}
	}
	return vars
}

// looksLikeAssignmentBefore checks if the trimmed Go buffer ends with `:=`, `=`, or `return`.
func looksLikeAssignmentBefore(buf string) bool {
	trimmed := strings.TrimSpace(buf)
	return strings.HasSuffix(trimmed, ":=") ||
		strings.HasSuffix(trimmed, "=") ||
		strings.HasSuffix(trimmed, "return")
}

func splitTopLevel(s string, sep byte) []string {
	var out []string
	depth := 0
	start := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			if depth > 0 {
				depth--
			}
		case sep:
			if depth == 0 {
				out = append(out, s[start:i])
				start = i + 1
			}
		}
	}
	out = append(out, s[start:])
	return out
}
