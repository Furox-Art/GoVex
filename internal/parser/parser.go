package parser

import (
	"fmt"
	"strings"
	"unicode"
)

// Parse parses a .gox source string into an AST File.
func Parse(src string) (*File, error) {
	p := &parser{
		src:  src,
		line: 1,
	}
	return p.parseFile()
}

type parser struct {
	src           string
	pos           int
	line          int
	nextJSID      int
	nextEarlyID   int
	activeComp    *Component
}

func (p *parser) parseFile() (*File, error) {
	file := &File{}
	seenDecl := false

	for {
		p.skipWhitespaceAndComments()
		if p.eof() {
			break
		}

		if p.peek() == '@' && strings.HasPrefix(p.src[p.pos:], "@style") {
			sb, err := p.parseStyleBlock()
			if err != nil {
				return nil, err
			}
			file.Styles = append(file.Styles, sb)
			continue
		}

		kw := p.peekIdent()
		switch kw {
		case "mod":
			p.readIdent()
			p.skipWhitespaceAndComments()
			name := p.readIdent()
			if name == "" {
				return nil, p.errf("expected module name after 'mod'")
			}
			if file.Module != "" {
				return nil, p.errf("duplicate 'mod' declaration")
			}
			file.Module = name

		case "from":
			if seenDecl {
				return nil, p.errf("imports ('from' / 'import') must appear before top-level Go declarations and components")
			}
			imp, err := p.parseGoxImport()
			if err != nil {
				return nil, err
			}
			file.GoxImports = append(file.GoxImports, imp)

		case "import":
			if seenDecl {
				return nil, p.errf("imports ('from' / 'import') must appear before top-level Go declarations and components")
			}
			imps, err := p.parseGoImports()
			if err != nil {
				return nil, err
			}
			file.GoImports = append(file.GoImports, imps...)

		case "type", "const", "var", "func":
			if file.Module == "" {
				return nil, p.errf("missing 'mod <name>' before top-level %q declaration", kw)
			}
			seenDecl = true
			decl, err := p.parseGoDecl(kw)
			if err != nil {
				return nil, err
			}
			file.GoDecls = append(file.GoDecls, decl)

		case "export":
			seenDecl = true
			p.readIdent()
			p.skipWhitespaceAndComments()
			if p.peekIdent() != "component" {
				return nil, p.errf("expected 'component' after 'export', got %q", p.peekIdent())
			}
			comp, err := p.parseComponent(true)
			if err != nil {
				return nil, err
			}
			file.Components = append(file.Components, comp)

		case "component":
			seenDecl = true
			comp, err := p.parseComponent(false)
			if err != nil {
				return nil, err
			}
			file.Components = append(file.Components, comp)

		default:
			return nil, p.errf("unexpected top-level token %q", kw)
		}
	}

	if file.Module == "" {
		return nil, fmt.Errorf("missing required 'mod <name>' declaration")
	}

	return file, nil
}

func (p *parser) parseGoDecl(kw string) (GoDecl, error) {
	startLine := p.line
	startPos := p.pos

	braceDepth := 0
	parenDepth := 0
	bracketDepth := 0
	sawBodyBrace := false
	var lastNonSpace byte

	isContChar := func(b byte) bool {
		switch b {
		case '=', ',', '+', '-', '*', '/', '%', '&', '|', '^', '!', ':', '.', '<', '>':
			return true
		default:
			return false
		}
	}

	for !p.eof() {
		ch := p.peek()
		if ch == '"' || ch == '\'' || ch == '`' {
			if _, err := p.readRawGoLiteral(); err != nil {
				return GoDecl{}, err
			}
			lastNonSpace = '"'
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
			closed := false
			for !p.eof() {
				if strings.HasPrefix(p.src[p.pos:], "*/") {
					p.advance()
					p.advance()
					closed = true
					break
				}
				p.advance()
			}
			if !closed {
				return GoDecl{}, p.errf("unterminated block comment in top-level %s declaration", kw)
			}
			continue
		}

		if braceDepth == 0 && parenDepth == 0 && bracketDepth == 0 {
			if kw == "func" {
				if sawBodyBrace {
					// Peek past horizontal spaces to see if `{` follows (e.g. `func() struct{...} {`)
					i := p.pos
					for i < len(p.src) && (p.src[i] == ' ' || p.src[i] == '\t' || p.src[i] == '\r') {
						i++
					}
					if i >= len(p.src) || p.src[i] != '{' {
						break
					}
				}
			} else {
				if ch == ';' {
					p.advance()
					break
				}
				if ch == '\n' && lastNonSpace != 0 && !isContChar(lastNonSpace) {
					break
				}
			}
		}

		p.advance()
		switch ch {
		case '{':
			braceDepth++
			if parenDepth == 0 && bracketDepth == 0 {
				sawBodyBrace = true
			}
		case '}':
			if braceDepth > 0 {
				braceDepth--
			}
		case '(':
			parenDepth++
		case ')':
			if parenDepth > 0 {
				parenDepth--
			}
		case '[':
			bracketDepth++
		case ']':
			if bracketDepth > 0 {
				bracketDepth--
			}
		}
		if ch != ' ' && ch != '\t' && ch != '\r' && ch != '\n' {
			lastNonSpace = ch
		}
	}

	if kw == "func" && !sawBodyBrace {
		return GoDecl{}, p.errf("unterminated top-level func declaration")
	}
	if braceDepth > 0 || parenDepth > 0 || bracketDepth > 0 {
		return GoDecl{}, p.errf("unterminated top-level %s declaration", kw)
	}

	return GoDecl{
		Code: strings.TrimSpace(p.src[startPos:p.pos]),
		Line: startLine,
	}, nil
}

// from "ui" use { Card, Button, Badge }
// from "ui/forms" use Input as TextInput
func (p *parser) parseGoxImport() (GoxImport, error) {
	line := p.line
	p.readIdent() // consume "from"
	p.skipWhitespaceAndComments()

	fromPath, err := p.readQuotedString()
	if err != nil {
		return GoxImport{}, err
	}

	p.skipWhitespaceAndComments()
	if p.readIdent() != "use" {
		return GoxImport{}, p.errf("expected 'use' in from-import")
	}
	p.skipWhitespaceAndComments()

	var items []ImportItem
	var files []string
	isNamed := false
	isCSS := false
	if p.consume('{') {
		isNamed = true
		p.skipWhitespaceAndComments()
		if p.peek() == '"' {
			isCSS = true
			for {
				p.skipWhitespaceAndComments()
				if p.consume('}') {
					break
				}
				f, err := p.readQuotedString()
				if err != nil {
					return GoxImport{}, err
				}
				files = append(files, f)
				p.skipWhitespaceAndComments()
				if !p.consume(',') {
					p.skipWhitespaceAndComments()
					if !p.consume('}') {
						return GoxImport{}, p.errf("expected ',' or '}' in CSS import list")
					}
					break
				}
			}
		} else {
			for {
				p.skipWhitespaceAndComments()
				if p.consume('}') {
					break
				}
				item, err := p.parseImportItem()
				if err != nil {
					return GoxImport{}, err
				}
				items = append(items, item)
				p.skipWhitespaceAndComments()
				if !p.consume(',') {
					p.skipWhitespaceAndComments()
					if !p.consume('}') {
						return GoxImport{}, p.errf("expected ',' or '}' in import list")
					}
					break
				}
			}
		}
	} else if p.peek() == '"' {
		isCSS = true
		f, err := p.readQuotedString()
		if err != nil {
			return GoxImport{}, err
		}
		files = append(files, f)
	} else {
		item, err := p.parseImportItem()
		if err != nil {
			return GoxImport{}, err
		}
		items = append(items, item)
	}

	return GoxImport{
		From:    fromPath,
		IsNamed: isNamed,
		IsCSS:   isCSS,
		Items:   items,
		Files:   files,
		Line:    line,
	}, nil
}

func (p *parser) parseImportItem() (ImportItem, error) {
	name := p.readIdent()
	if name == "" {
		return ImportItem{}, p.errf("expected imported symbol name")
	}
	p.skipHorizontalSpace()
	alias := ""
	if p.peekIdent() == "as" {
		p.readIdent()
		p.skipHorizontalSpace()
		alias = p.readIdent()
		if alias == "" {
			return ImportItem{}, p.errf("expected alias after 'as'")
		}
	}
	return ImportItem{Name: name, Alias: alias}, nil
}

func (p *parser) parseGoImports() ([]GoImport, error) {
	p.readIdent() // consume "import"
	p.skipWhitespaceAndComments()

	var imports []GoImport
	if p.consume('(') {
		for {
			p.skipWhitespaceAndComments()
			if p.eof() {
				return nil, p.errf("unterminated import block")
			}
			if p.consume(')') {
				break
			}
			imp, err := p.parseSingleGoImport()
			if err != nil {
				return nil, err
			}
			imports = append(imports, imp)
		}
	} else {
		imp, err := p.parseSingleGoImport()
		if err != nil {
			return nil, err
		}
		imports = append(imports, imp)
	}
	return imports, nil
}

func (p *parser) parseSingleGoImport() (GoImport, error) {
	line := p.line
	alias := ""
	if p.peek() != '"' {
		if p.peek() == '.' || p.peek() == '_' {
			alias = string(p.advance())
		} else {
			alias = p.readIdent()
		}
		p.skipHorizontalSpace()
	}
	path, err := p.readQuotedString()
	if err != nil {
		return GoImport{}, err
	}
	return GoImport{Alias: alias, Path: path, Line: line}, nil
}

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

// parseElement parses `<Tag attr=...>...</Tag>` or `<Tag ... />`.
func (p *parser) parseElement() (*ElementNode, error) {
	line := p.line
	if !p.consume('<') {
		return nil, p.errf("expected '<' to start HTML/JSX element")
	}

	tag := p.readTagName()
	if tag == "" {
		return nil, p.errf("expected tag name after '<'")
	}

	el := &ElementNode{
		Tag:         tag,
		IsComponent: isComponentTag(tag),
		Line:        line,
	}

	// Parse attributes
	for {
		p.skipWhitespaceAndComments()
		if p.eof() {
			return nil, p.errf("unterminated opening tag <%s>", tag)
		}
		if p.consumeString("/>") {
			el.SelfClosing = true
			return el, nil
		}
		if p.consume('>') {
			break
		}
		attr, err := p.parseAttr()
		if err != nil {
			return nil, err
		}
		el.Attrs = append(el.Attrs, attr)
	}

	// Parse children until </Tag>
	children, err := p.parseChildren(tag)
	if err != nil {
		return nil, err
	}
	el.Children = children
	return el, nil
}

func (p *parser) parseAttr() (Attr, error) {
	line := p.line
	name := p.readAttrName()
	if name == "" {
		return Attr{}, p.errf("expected attribute name")
	}
	p.skipWhitespaceAndComments()

	if !p.consume('=') {
		return Attr{Name: name, Kind: AttrBool, Line: line}, nil
	}
	p.skipWhitespaceAndComments()

	if p.peek() == '"' {
		val, err := p.readQuotedString()
		if err != nil {
			return Attr{}, err
		}
		return Attr{Name: name, Kind: AttrString, Value: val, Line: line}, nil
	}

	if p.consume('{') {
		p.skipWhitespaceAndComments()
		if strings.HasPrefix(p.src[p.pos:], "@js") {
			jsCall, err := p.parseJSCall(false, true)
			if err != nil {
				return Attr{}, err
			}
			p.skipWhitespaceAndComments()
			if !p.consume('}') {
				return Attr{}, p.errf("expected '}' after @js(...) attribute")
			}
			if p.activeComp != nil {
				p.activeComp.JSCalls = append(p.activeComp.JSCalls, jsCall)
			}
			return Attr{
				Name:   name,
				Kind:   AttrJS,
				Value:  jsCall.Code,
				JSCall: &jsCall,
				Line:   line,
			}, nil
		}

		expr := strings.TrimSpace(p.readUntilMatching('{', '}'))
		return Attr{Name: name, Kind: AttrExpr, Value: expr, Line: line}, nil
	}

	return Attr{}, p.errf("expected '\"' or '{' for attribute %q value", name)
}

func (p *parser) parseChildren(closingTag string) ([]Node, error) {
	var children []Node

	for !p.eof() {
		// Check for closing tag </closingTag>
		if closingTag != "" && strings.HasPrefix(p.src[p.pos:], "</") {
			p.advance()
			p.advance()
			endTag := p.readTagName()
			p.skipWhitespaceAndComments()
			if !p.consume('>') {
				return nil, p.errf("expected '>' after '</%s'", endTag)
			}
			if endTag != closingTag {
				return nil, p.errf("mismatched closing tag </%s>, expected </%s>", endTag, closingTag)
			}
			return children, nil
		}

		// End of control-flow block `}`
		if closingTag == "" && p.peek() == '}' {
			p.advance()
			return children, nil
		}

		// HTML comment <!-- ... -->
		if strings.HasPrefix(p.src[p.pos:], "<!--") {
			p.advance()
			p.advance()
			p.advance()
			p.advance()
			for !p.eof() && !strings.HasPrefix(p.src[p.pos:], "-->") {
				p.advance()
			}
			if !p.eof() {
				p.advance()
				p.advance()
				p.advance()
			}
			continue
		}

		// Nested element
		if p.peek() == '<' {
			child, err := p.parseElement()
			if err != nil {
				return nil, err
			}
			children = append(children, child)
			continue
		}

		// Embedded Go block: @go(...)
		if strings.HasPrefix(p.src[p.pos:], "@go") {
			gb, err := p.parseGoBlock()
			if err != nil {
				return nil, err
			}
			children = append(children, gb)
			continue
		}

		// Expression interpolation {expr} or {@go(...)}
		if p.peek() == '{' {
			line := p.line
			p.advance()
			savedPos, savedLine := p.pos, p.line
			p.skipWhitespaceAndComments()
			if strings.HasPrefix(p.src[p.pos:], "@go") {
				gb, err := p.parseGoBlock()
				if err != nil {
					return nil, err
				}
				p.skipWhitespaceAndComments()
				if !p.consume('}') {
					return nil, p.errf("expected '}' after {@go(...)}")
				}
				children = append(children, gb)
				continue
			}
			p.pos, p.line = savedPos, savedLine
			expr := strings.TrimSpace(p.readUntilMatching('{', '}'))
			children = append(children, &ExprNode{Expr: expr, Line: line})
			continue
		}

		// Literal text until '<', '{', '@go', or '}' (when inside a block)
		line := p.line
		text := p.readJSXText(closingTag == "")
		if normalized := normalizeJSXText(text); normalized != "" {
			children = append(children, &TextNode{Text: normalized, Line: line})
		}
	}

	if closingTag != "" {
		return nil, p.errf("unclosed tag <%s>", closingTag)
	}
	return nil, p.errf("unclosed control flow block: missing '}'")
}

// parseGoBlock parses `@go(...)` inside HTML/JSX.
// Inside `@go(...)`, arbitrary Go code is preserved verbatim and any embedded `<Tag>...</Tag>`
// is parsed as an ElementNode segment.
func (p *parser) parseGoBlock() (*GoBlockNode, error) {
	line := p.line
	if !p.consumeString("@go") {
		return nil, p.errf("expected '@go'")
	}
	p.skipHorizontalSpace()
	if !p.consume('(') {
		return nil, p.errf("expected '(' after '@go'")
	}

	gb := &GoBlockNode{Line: line}
	var codeBuf strings.Builder
	parenDepth := 1

	flushCode := func() {
		if codeBuf.Len() > 0 {
			gb.Segments = append(gb.Segments, GoSegment{Code: codeBuf.String()})
			codeBuf.Reset()
		}
	}

	for !p.eof() {
		ch := p.peek()

		// Preserve Go comments
		if strings.HasPrefix(p.src[p.pos:], "//") {
			start := p.pos
			for !p.eof() && p.peek() != '\n' {
				p.advance()
			}
			codeBuf.WriteString(p.src[start:p.pos])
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
			codeBuf.WriteString(p.src[start:p.pos])
			continue
		}

		// Preserve Go string/rune literals
		if ch == '"' || ch == '\'' || ch == '`' {
			lit, err := p.readRawGoLiteral()
			if err != nil {
				return nil, err
			}
			codeBuf.WriteString(lit)
			continue
		}

		if ch == '(' {
			parenDepth++
			codeBuf.WriteByte(p.advance())
			continue
		}
		if ch == ')' {
			parenDepth--
			p.advance()
			if parenDepth == 0 {
				flushCode()
				return gb, nil
			}
			codeBuf.WriteByte(')')
			continue
		}

		// Detect embedded JSX element `<Tag...>` vs Go `<` comparison operator:
		// A JSX element starts with `<` followed immediately by an ASCII letter,
		// and is preceded by whitespace/start/`{`/`(`/`:`/`;` (not an identifier, number, `)`, `]`).
		if ch == '<' && p.looksLikeJSXStart(codeBuf.String()) {
			flushCode()
			el, err := p.parseElement()
			if err != nil {
				return nil, err
			}
			gb.Segments = append(gb.Segments, GoSegment{Element: el})
			continue
		}

		codeBuf.WriteByte(p.advance())
	}

	return nil, p.errf("unterminated @go(...) block: missing ')'")
}

// looksLikeJSXStart distinguishes `<li ...>` from Go comparisons like `i < n` or channel `<-`.
func (p *parser) looksLikeJSXStart(precedingCode string) bool {
	if p.pos+1 >= len(p.src) {
		return false
	}
	next := p.src[p.pos+1]
	if !((next >= 'a' && next <= 'z') || (next >= 'A' && next <= 'Z')) {
		return false
	}
	// If preceded by a newline (new statement line), `<Tag` is a JSX element (not a Go `<` comparison).
	trailingWS := precedingCode[len(strings.TrimRight(precedingCode, " \t\r\n")):]
	if strings.Contains(trailingWS, "\n") {
		return true
	}
	trimmed := strings.TrimRight(precedingCode, " \t\r\n")
	if trimmed == "" {
		return true
	}
	last := trimmed[len(trimmed)-1]
	switch last {
	case '{', '}', ';', ':', '(', ',':
		return true
	}
	return false
}

func (p *parser) readJSXText(stopAtRightBrace bool) string {
	start := p.pos
	for !p.eof() {
		ch := p.peek()
		if ch == '<' || ch == '{' {
			break
		}
		if ch == '@' && strings.HasPrefix(p.src[p.pos:], "@go") {
			break
		}
		if stopAtRightBrace && ch == '}' {
			break
		}
		p.advance()
	}
	return p.src[start:p.pos]
}

// normalizeJSXText collapses runs of whitespace to single spaces while preserving
// inline leading/trailing spaces (e.g. `{a} / {b} terminées`) and trimming pure-indentation newlines.
func normalizeJSXText(s string) string {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		return ""
	}

	// Preserve a single leading space only if leading whitespace has no newline (inline text after `{expr}` or `<tag>`)
	leadWS := s[:len(s)-len(strings.TrimLeftFunc(s, unicode.IsSpace))]
	trailWS := s[len(strings.TrimRightFunc(s, unicode.IsSpace)):]

	var b strings.Builder
	if leadWS != "" && !strings.Contains(leadWS, "\n") {
		b.WriteByte(' ')
	}

	inSpace := false
	for _, r := range trimmed {
		if unicode.IsSpace(r) {
			if !inSpace {
				b.WriteByte(' ')
				inSpace = true
			}
		} else {
			b.WriteRune(r)
			inSpace = false
		}
	}

	if trailWS != "" && !strings.Contains(trailWS, "\n") {
		b.WriteByte(' ')
	}
	return b.String()
}

// --- Low-level lexer helpers ---

func (p *parser) eof() bool {
	return p.pos >= len(p.src)
}

func (p *parser) peek() byte {
	if p.eof() {
		return 0
	}
	return p.src[p.pos]
}

func (p *parser) peekIsHorizontalSpace() bool {
	if p.eof() {
		return false
	}
	ch := p.src[p.pos]
	return ch == ' ' || ch == '\t'
}

func (p *parser) advance() byte {
	ch := p.src[p.pos]
	p.pos++
	if ch == '\n' {
		p.line++
	}
	return ch
}

func (p *parser) consume(ch byte) bool {
	if !p.eof() && p.src[p.pos] == ch {
		p.advance()
		return true
	}
	return false
}

func (p *parser) consumeString(s string) bool {
	if strings.HasPrefix(p.src[p.pos:], s) {
		for i := 0; i < len(s); i++ {
			p.advance()
		}
		return true
	}
	return false
}

func (p *parser) skipHorizontalSpace() {
	for !p.eof() && (p.peek() == ' ' || p.peek() == '\t') {
		p.advance()
	}
}

func (p *parser) skipWhitespaceAndComments() {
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

func isIdentStart(ch byte) bool {
	r := rune(ch)
	return unicode.IsLetter(r) || r == '_'
}

func isIdentPart(ch byte) bool {
	r := rune(ch)
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'
}

// isComponentTag returns true for `<Card>` or qualified `<ui.Card>`.
func isComponentTag(tag string) bool {
	if tag == "" {
		return false
	}
	if idx := strings.LastIndexByte(tag, '.'); idx != -1 && idx+1 < len(tag) {
		return unicode.IsUpper(rune(tag[idx+1]))
	}
	return unicode.IsUpper(rune(tag[0]))
}

func (p *parser) peekIdent() string {
	start := p.pos
	i := start
	if i < len(p.src) && isIdentStart(p.src[i]) {
		i++
		for i < len(p.src) && isIdentPart(p.src[i]) {
			i++
		}
	}
	return p.src[start:i]
}

func (p *parser) readIdent() string {
	start := p.pos
	if !p.eof() && isIdentStart(p.peek()) {
		p.advance()
		for !p.eof() && isIdentPart(p.peek()) {
			p.advance()
		}
	}
	return p.src[start:p.pos]
}

func (p *parser) readTagName() string {
	start := p.pos
	for !p.eof() {
		ch := p.peek()
		if isIdentPart(ch) || ch == '-' || ch == '.' {
			p.advance()
		} else {
			break
		}
	}
	return p.src[start:p.pos]
}

func (p *parser) readAttrName() string {
	start := p.pos
	for !p.eof() {
		ch := p.peek()
		if isIdentPart(ch) || ch == '-' || ch == ':' {
			p.advance()
		} else {
			break
		}
	}
	return p.src[start:p.pos]
}

func (p *parser) readQuotedString() (string, error) {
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

func (p *parser) readRawGoLiteral() (string, error) {
	quote := p.advance()
	var b strings.Builder
	b.WriteByte(quote)
	for !p.eof() {
		ch := p.advance()
		b.WriteByte(ch)
		if ch == quote {
			return b.String(), nil
		}
		if quote != '`' && ch == '\\' && !p.eof() {
			b.WriteByte(p.advance())
		}
	}
	return "", p.errf("unterminated literal starting with %c", quote)
}

func (p *parser) readLineExpr() string {
	var b strings.Builder
	depth := 0
	for !p.eof() {
		ch := p.peek()
		if ch == '\n' && depth == 0 {
			break
		}
		if ch == '"' || ch == '\'' || ch == '`' {
			lit, _ := p.readRawGoLiteral()
			b.WriteString(lit)
			continue
		}
		if strings.HasPrefix(p.src[p.pos:], "//") && depth == 0 {
			break
		}
		if ch == '(' || ch == '[' || ch == '{' {
			depth++
		} else if (ch == ')' || ch == ']' || ch == '}') && depth > 0 {
			depth--
		}
		b.WriteByte(p.advance())
	}
	return b.String()
}

func (p *parser) readUntilMatching(open, closeCh byte) string {
	var b strings.Builder
	depth := 1
	for !p.eof() {
		ch := p.peek()
		if ch == '"' || ch == '\'' || ch == '`' {
			lit, _ := p.readRawGoLiteral()
			b.WriteString(lit)
			continue
		}
		if ch == open {
			depth++
			b.WriteByte(p.advance())
			continue
		}
		if ch == closeCh {
			depth--
			p.advance()
			if depth == 0 {
				return b.String()
			}
			b.WriteByte(closeCh)
			continue
		}
		b.WriteByte(p.advance())
	}
	return b.String()
}

func (p *parser) errf(format string, args ...any) error {
	return fmt.Errorf("line %d: %s", p.line, fmt.Sprintf(format, args...))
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
