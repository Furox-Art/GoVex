package vex

import (
	"bytes"
	"fmt"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/newoxanamerym/GoVex/internal/diag"
	"github.com/newoxanamerym/GoVex/internal/parser"
)

func (c *compiler) emitView(w *bytes.Buffer, node parser.Node) error {
	switch n := node.(type) {
	case *parser.ElementNode:
		return c.emitElement(w, n)
	case *parser.TextNode:
		fmt.Fprintf(w, "\t\tif _, err := io.WriteString(w, %q); err != nil { return err }\n", n.Text)
		return nil
	case *parser.ExprNode:
		expr := translateExpr(n.Expr)
		fmt.Fprintf(w, "\t\tif err := goxrt.WriteEscaped(w, %s); err != nil { return err }\n", expr)
		return nil
	case *parser.GoBlockNode:
		for _, seg := range n.Segments {
			if seg.Element != nil {
				if err := c.emitElement(w, seg.Element); err != nil {
					return err
				}
			} else if seg.Code != "" {
				w.WriteString(seg.Code)
				if !strings.HasSuffix(seg.Code, "\n") {
					w.WriteByte('\n')
				}
			}
		}
		return nil
	default:
		return fmt.Errorf("vex: unsupported AST node %T", node)
	}
}

func (c *compiler) emitElement(w *bytes.Buffer, el *parser.ElementNode) error {
	if el.IsComponent {
		return c.emitChildComponent(w, el)
	}

	fmt.Fprintf(w, "\t\tif _, err := io.WriteString(w, %q); err != nil { return err }\n", "<"+el.Tag)

	var hasDynStyle bool
	var styleExpr string
	classExpr := `""`
	for _, attr := range el.Attrs {
		if attr.Name == "style" && attr.Kind == parser.AttrExpr {
			hasDynStyle = true
			styleExpr = translateExpr(attr.Value)
		}
	}
	if hasDynStyle {
		for _, attr := range el.Attrs {
			if attr.Name == "style" && attr.Kind == parser.AttrExpr {
				continue
			}
			if attr.Name == "class" {
				switch attr.Kind {
				case parser.AttrString:
					classExpr = fmt.Sprintf("%q", attr.Value)
					continue
				case parser.AttrExpr:
					classExpr = translateExpr(attr.Value)
					continue
				}
			}
			if err := c.emitAttr(w, attr); err != nil {
				return err
			}
		}
		fmt.Fprintf(w, "\t\tif err := goxrt.WriteClassAndStyle(w, ctx, %s, %s); err != nil { return err }\n", classExpr, styleExpr)
	} else {
		for _, attr := range el.Attrs {
			if err := c.emitAttr(w, attr); err != nil {
				return err
			}
		}
	}

	if el.SelfClosing {
		w.WriteString("\t\tif _, err := io.WriteString(w, \" />\"); err != nil { return err }\n")
		return nil
	}

	w.WriteString("\t\tif _, err := io.WriteString(w, \">\"); err != nil { return err }\n")
	for _, ch := range el.Children {
		if err := c.emitView(w, ch); err != nil {
			return err
		}
	}
	fmt.Fprintf(w, "\t\tif _, err := io.WriteString(w, %q); err != nil { return err }\n", "</"+el.Tag+">")
	return nil
}

// emitChildComponent renders a child GoX component tag like `<Header title="..." />` or `<ui.Header ... />`.
// If the component was imported via `from "..." use { Header }` or `from "..." use ui`, emits a real Go component call;
// otherwise falls back to a semantic wrapper `<div data-gox-component="...">`.
func (c *compiler) emitChildComponent(w *bytes.Buffer, el *parser.ElementNode) error {
	ctor := ""
	if mapped, ok := c.compSymbols[el.Tag]; ok {
		ctor = mapped
	} else if dotIdx := strings.IndexByte(el.Tag, '.'); dotIdx != -1 {
		ns := el.Tag[:dotIdx]
		sym := el.Tag[dotIdx+1:]
		if modInfo, ok := c.nsModules[ns]; ok {
			compInfo, exists := modInfo.Components[sym]
			if !exists || !compInfo.Exported {
				var hints []string
				if exists && !compInfo.Exported {
					hints = append(hints, fmt.Sprintf("add \"export\" before \"component %s\" (%s:%d)", sym, filepath.Base(compInfo.File), compInfo.Line))
				}
				return diag.Diagnostic{
					File:     c.diagFile(),
					Line:     el.Line,
					Code:     "E031",
					Severity: diag.Error,
					Message:  fmt.Sprintf("%q is not exported by module %q", sym, ns),
					Hints:    hints,
				}
			}
			ctor = ns + ".New" + sym
		}
	}

	if ctor != "" {
		c.childCounter++
		c.usesFmt = true
		var propArgs []string
		keyExpr := ""
		for _, attr := range el.Attrs {
			if attr.Name == "key" {
				if attr.Kind == parser.AttrString {
					keyExpr = fmt.Sprintf("%q", el.Tag+":"+attr.Value)
				} else if attr.Kind == parser.AttrExpr {
					keyExpr = fmt.Sprintf("fmt.Sprintf(%q, %s)", el.Tag+":%v", translateExpr(attr.Value))
				}
				continue
			}
			switch attr.Kind {
			case parser.AttrString:
				propArgs = append(propArgs, fmt.Sprintf("%q", attr.Value))
			case parser.AttrExpr:
				propArgs = append(propArgs, translateExpr(attr.Value))
			case parser.AttrBool:
				propArgs = append(propArgs, "true")
			}
		}
		if keyExpr == "" {
			w.WriteString("\t\t__childSeq++\n")
			keyExpr = fmt.Sprintf("fmt.Sprintf(%q, __childSeq)", el.Tag+":#%d")
		}
		allArgs := append([]string{"ctx"}, propArgs...)
		sigExpr := "goxrt.PropsSig(" + strings.Join(propArgs, ", ") + ")"
		fmt.Fprintf(w, "\t\tif err := ctx.MountChild(%s, %s, func() goxrt.Component { return %s(%s) }).Render(w); err != nil { return err }\n",
			keyExpr, sigExpr, ctor, strings.Join(allArgs, ", "))
		return nil
	}

	fmt.Fprintf(w, "\t\tif _, err := io.WriteString(w, %q); err != nil { return err }\n", fmt.Sprintf(`<div data-gox-component=%q`, el.Tag))
	for _, attr := range el.Attrs {
		if err := c.emitAttr(w, attr); err != nil {
			return err
		}
	}
	w.WriteString("\t\tif _, err := io.WriteString(w, \">\"); err != nil { return err }\n")
	for _, ch := range el.Children {
		if err := c.emitView(w, ch); err != nil {
			return err
		}
	}
	w.WriteString("\t\tif _, err := io.WriteString(w, \"</div>\"); err != nil { return err }\n")
	return nil
}

func (c *compiler) emitAttr(w *bytes.Buffer, attr parser.Attr) error {
	switch attr.Kind {
	case parser.AttrBool:
		fmt.Fprintf(w, "\t\tif _, err := io.WriteString(w, %q); err != nil { return err }\n", " "+attr.Name)
		return nil

	case parser.AttrString:
		fmt.Fprintf(w, "\t\tif err := goxrt.WriteAttr(w, %q, %q); err != nil { return err }\n", attr.Name, attr.Value)
		return nil

	case parser.AttrJS:
		// Client-only event: e.g. onClick={@js(window.scrollTo(0, 0))} -> data-gox-js-click="window.scrollTo(0, 0)"
		eventName := strings.ToLower(strings.TrimPrefix(attr.Name, "on"))
		fmt.Fprintf(w, "\t\tif err := goxrt.WriteAttr(w, %q, %q); err != nil { return err }\n", "data-gox-js-"+eventName, attr.Value)
		return nil

	case parser.AttrExpr:
		// Two-way buffered binding: bind={input}
		if attr.Name == "bind" {
			varName := strings.TrimSpace(attr.Value)
			c.boundFields[varName] = true
			fmt.Fprintf(w, "\t\tif err := goxrt.WriteAttr(w, \"data-gox-bind\", %q); err != nil { return err }\n", varName)
			fmt.Fprintf(w, "\t\tif err := goxrt.WriteAttr(w, \"value\", %s); err != nil { return err }\n", varName)
			return nil
		}

		// Server-side event handler: onClick={...}, onSubmit={...}
		if strings.HasPrefix(attr.Name, "on") && len(attr.Name) > 2 && unicode.IsUpper(rune(attr.Name[2])) {
			c.evtCounter++
			c.usesFmt = true
			eventName := strings.ToLower(strings.TrimPrefix(attr.Name, "on"))
			handlerCall := translateHandlerExpr(attr.Value)
			w.WriteString("\t\t__evtSeq++\n")
			fmt.Fprintf(w, "\t\t__evtID_%d := fmt.Sprintf(\"evt_%d_%%d\", __evtSeq)\n", c.evtCounter, c.evtCounter)
			fmt.Fprintf(w, "\t\tctx.RegisterHandler(__evtID_%d, func(_ []any) { %s })\n", c.evtCounter, handlerCall)
			fmt.Fprintf(w, "\t\tif err := goxrt.WriteAttr(w, %q, __evtID_%d); err != nil { return err }\n", "data-gox-on-"+eventName, c.evtCounter)
			return nil
		}

		// Regular dynamic attribute: e.g. class={item.Done ? "done" : ""}
		expr := translateExpr(attr.Value)
		fmt.Fprintf(w, "\t\tif err := goxrt.WriteAttr(w, %q, %s); err != nil { return err }\n", attr.Name, expr)
		return nil
	}
	return nil
}
