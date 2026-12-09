package parser

import (
	"fmt"
	"strings"
)

func (p *parser) parseAppBlock() (*AppConfig, error) {
	line := p.line
	p.readIdent() // "app"
	p.skipWhitespaceAndComments()
	if !p.consume('{') {
		return nil, p.errf("expected '{' after 'app'")
	}

	cfg := &AppConfig{Line: line}
	for {
		p.skipWhitespaceAndComments()
		if p.eof() {
			return nil, p.errf("unterminated 'app' block")
		}
		if p.consume('}') {
			return cfg, nil
		}

		fieldLine := p.line
		key := p.readIdent()
		if key == "" {
			return nil, p.errf("expected field name inside 'app' block")
		}
		p.skipWhitespaceAndComments()

		if key == "head" {
			if !p.consume('(') {
				return nil, p.errf("expected '(' after 'head'")
			}
			for {
				p.skipWhitespaceAndComments()
				if p.eof() {
					return nil, p.errf("unterminated 'head (...)' block")
				}
				if p.consume(')') {
					break
				}
				if p.peek() != '<' {
					return nil, p.errf("expected HTML element '<...>' inside 'head (...)'")
				}
				el, err := p.parseElement()
				if err != nil {
					return nil, err
				}
				cfg.Head = append(cfg.Head, el)
			}
			continue
		}

		if !p.consume('=') {
			return nil, p.errf("expected '=' after %q in 'app' block", key)
		}
		p.skipWhitespaceAndComments()
		val, err := p.readQuotedString()
		if err != nil {
			return nil, err
		}

		switch key {
		case "lang":
			cfg.Lang = val
		case "title":
			cfg.Title = val
		case "titleTemplate":
			cfg.TitleTemplate = val
		case "src":
			cfg.Src = val
			cfg.SrcLine = fieldLine
		case "static":
			cfg.Static = val
			cfg.StaticLine = fieldLine
		case "transitions":
			cfg.Transitions = val
			cfg.TransitionsLine = fieldLine
		default:
			return nil, p.errf("unknown 'app' configuration field %q", key)
		}
	}
}

func (p *parser) parseRouteBlock(exported bool) (*RouteBlock, error) {
	line := p.line
	p.readIdent() // "routes"
	p.skipWhitespaceAndComments()

	name := ""
	if p.peek() != '{' {
		name = p.readIdent()
		if name == "" {
			return nil, p.errf("expected route block name or '{' after 'routes'")
		}
		p.skipWhitespaceAndComments()
	}
	if exported && name == "" {
		return nil, p.errf("expected name after 'export routes'")
	}

	layouts, guards, entries, err := p.parseRouteBody()
	if err != nil {
		return nil, err
	}
	return &RouteBlock{
		Exported: exported,
		Name:     name,
		Layouts:  layouts,
		Guards:   guards,
		Entries:  entries,
		Line:     line,
	}, nil
}

func (p *parser) parseRouteBody() (layouts []string, guards []string, entries []RouteEntry, err error) {
	if !p.consume('{') {
		return nil, nil, nil, p.errf("expected '{' to open routes block")
	}

	for {
		p.skipWhitespaceAndComments()
		if p.eof() {
			return nil, nil, nil, p.errf("unterminated routes block")
		}
		if p.consume('}') {
			return layouts, guards, entries, nil
		}

		line := p.line
		if p.peek() == '"' {
			pattern, err := p.readQuotedString()
			if err != nil {
				return nil, nil, nil, err
			}
			p.skipWhitespaceAndComments()

			switch {
			case p.peek() == '{':
				subLayouts, subGuards, children, err := p.parseRouteBody()
				if err != nil {
					return nil, nil, nil, err
				}
				entries = append(entries, RouteEntry{
					Kind:     RouteGroup,
					Pattern:  pattern,
					Layouts:  subLayouts,
					Guards:   subGuards,
					Children: children,
					Line:     line,
				})
			case p.consumeString("->"):
				p.skipWhitespaceAndComments()
				target, err := p.readQualifiedIdent()
				if err != nil {
					return nil, nil, nil, err
				}
				entries = append(entries, RouteEntry{
					Kind:    RouteTarget,
					Pattern: pattern,
					Target:  target,
					Line:    line,
				})
			case p.consumeString("=>"):
				p.skipWhitespaceAndComments()
				target, err := p.readQuotedString()
				if err != nil {
					return nil, nil, nil, err
				}
				entries = append(entries, RouteEntry{
					Kind:    RouteRedirect,
					Pattern: pattern,
					Target:  target,
					Line:    line,
				})
			default:
				return nil, nil, nil, p.errf("expected '->', '=>', or '{' after route pattern %q", pattern)
			}
			continue
		}

		ident := p.readIdent()
		if ident == "" {
			return nil, nil, nil, p.errf("unexpected character %q in routes block", p.peek())
		}
		p.skipWhitespaceAndComments()

		switch ident {
		case "layout":
			target, err := p.readQualifiedIdent()
			if err != nil {
				return nil, nil, nil, fmt.Errorf("layout: %w", err)
			}
			layouts = append(layouts, target)
		case "guard":
			target, err := p.readQualifiedIdent()
			if err != nil {
				return nil, nil, nil, fmt.Errorf("guard: %w", err)
			}
			guards = append(guards, target)
		case "_":
			if !p.consumeString("->") {
				return nil, nil, nil, p.errf("expected '->' after '_' fallback route")
			}
			p.skipWhitespaceAndComments()
			target, err := p.readQualifiedIdent()
			if err != nil {
				return nil, nil, nil, err
			}
			entries = append(entries, RouteEntry{
				Kind:   RouteFallback,
				Target: target,
				Line:   line,
			})
		default:
			return nil, nil, nil, p.errf("unexpected directive %q inside routes block", ident)
		}
	}
}

func (p *parser) readQualifiedIdent() (string, error) {
	first := p.readIdent()
	if first == "" {
		return "", p.errf("expected identifier")
	}
	var b strings.Builder
	b.WriteString(first)
	for p.consume('.') {
		part := p.readIdent()
		if part == "" {
			return "", p.errf("expected identifier after '.'")
		}
		b.WriteByte('.')
		b.WriteString(part)
	}
	return b.String(), nil
}
