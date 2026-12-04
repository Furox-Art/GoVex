package styles

import (
	"fmt"
	"strings"
)

// Style provides a Flutter-inspired typed styling struct in pure Go.
// It implements fmt.Stringer so it can be passed directly to JSX `style={myStyle}`.
type Style struct {
	Display        string
	FlexDirection  string
	JustifyContent string
	AlignItems     string
	FlexWrap       string
	Gap            string
	Flex           string

	Width     string
	Height    string
	MinWidth  string
	MaxWidth  string
	MinHeight string
	MaxHeight string

	Margin  string
	Padding string

	Bg         string
	Color      string
	Border     string
	Radius     string
	Shadow     string
	Opacity    string
	Cursor     string
	Transition string

	FontFamily string
	FontSize   string
	FontWeight string
	TextAlign  string
	LineHeight string

	// Extra allows any raw CSS property not yet covered by a typed field.
	Extra map[string]string
}

// String serializes Style into an inline CSS string (implements fmt.Stringer).
func (s Style) String() string {
	return s.CSS()
}

// CSS builds the inline CSS declaration string (e.g. "background:#fff;padding:16px;").
func (s Style) CSS() string {
	var b strings.Builder
	writeProp := func(k, v string) {
		if v == "" {
			return
		}
		b.WriteString(k)
		b.WriteByte(':')
		b.WriteString(v)
		b.WriteByte(';')
	}

	writeProp("display", s.Display)
	writeProp("flex-direction", s.FlexDirection)
	writeProp("justify-content", s.JustifyContent)
	writeProp("align-items", s.AlignItems)
	writeProp("flex-wrap", s.FlexWrap)
	writeProp("gap", s.Gap)
	writeProp("flex", s.Flex)

	writeProp("width", s.Width)
	writeProp("height", s.Height)
	writeProp("min-width", s.MinWidth)
	writeProp("max-width", s.MaxWidth)
	writeProp("min-height", s.MinHeight)
	writeProp("max-height", s.MaxHeight)

	writeProp("margin", s.Margin)
	writeProp("padding", s.Padding)

	writeProp("background", s.Bg)
	writeProp("color", s.Color)
	writeProp("border", s.Border)
	writeProp("border-radius", s.Radius)
	writeProp("box-shadow", s.Shadow)
	writeProp("opacity", s.Opacity)
	writeProp("cursor", s.Cursor)
	writeProp("transition", s.Transition)

	writeProp("font-family", s.FontFamily)
	writeProp("font-size", s.FontSize)
	writeProp("font-weight", s.FontWeight)
	writeProp("text-align", s.TextAlign)
	writeProp("line-height", s.LineHeight)

	for k, v := range s.Extra {
		writeProp(k, v)
	}
	return b.String()
}

// Merge returns a new Style combining s with non-empty fields from override (Flutter copyWith-style).
func (s Style) Merge(override Style) Style {
	pick := func(a, b string) string {
		if b != "" {
			return b
		}
		return a
	}
	out := Style{
		Display:        pick(s.Display, override.Display),
		FlexDirection:  pick(s.FlexDirection, override.FlexDirection),
		JustifyContent: pick(s.JustifyContent, override.JustifyContent),
		AlignItems:     pick(s.AlignItems, override.AlignItems),
		FlexWrap:       pick(s.FlexWrap, override.FlexWrap),
		Gap:            pick(s.Gap, override.Gap),
		Flex:           pick(s.Flex, override.Flex),
		Width:          pick(s.Width, override.Width),
		Height:         pick(s.Height, override.Height),
		MinWidth:       pick(s.MinWidth, override.MinWidth),
		MaxWidth:       pick(s.MaxWidth, override.MaxWidth),
		MinHeight:      pick(s.MinHeight, override.MinHeight),
		MaxHeight:      pick(s.MaxHeight, override.MaxHeight),
		Margin:         pick(s.Margin, override.Margin),
		Padding:        pick(s.Padding, override.Padding),
		Bg:             pick(s.Bg, override.Bg),
		Color:          pick(s.Color, override.Color),
		Border:         pick(s.Border, override.Border),
		Radius:         pick(s.Radius, override.Radius),
		Shadow:         pick(s.Shadow, override.Shadow),
		Opacity:        pick(s.Opacity, override.Opacity),
		Cursor:         pick(s.Cursor, override.Cursor),
		Transition:     pick(s.Transition, override.Transition),
		FontFamily:     pick(s.FontFamily, override.FontFamily),
		FontSize:       pick(s.FontSize, override.FontSize),
		FontWeight:     pick(s.FontWeight, override.FontWeight),
		TextAlign:      pick(s.TextAlign, override.TextAlign),
		LineHeight:     pick(s.LineHeight, override.LineHeight),
	}
	if len(s.Extra) > 0 || len(override.Extra) > 0 {
		out.Extra = make(map[string]string, len(s.Extra)+len(override.Extra))
		for k, v := range s.Extra {
			out.Extra[k] = v
		}
		for k, v := range override.Extra {
			out.Extra[k] = v
		}
	}
	return out
}

// Unit helpers (Flutter EdgeInsets-inspired)
func Px(n int) string       { return fmt.Sprintf("%dpx", n) }
func Rem(n float64) string  { return fmt.Sprintf("%grem", n) }
func Pct(n float64) string  { return fmt.Sprintf("%g%%", n) }
func EdgeAll(v string) string { return v }
func EdgeXY(vertical, horizontal string) string {
	return vertical + " " + horizontal
}
func Border(widthPx int, color string) string {
	return fmt.Sprintf("%dpx solid %s", widthPx, color)
}

// Colors provides a clean default palette for quick prototyping.
var Colors = struct {
	White   string
	Black   string
	Gray50  string
	Gray100 string
	Gray200 string
	Gray700 string
	Gray900 string
	Blue500 string
	Blue600 string
	Green600 string
	Red600  string
}{
	White:    "#ffffff",
	Black:    "#000000",
	Gray50:   "#f9fafb",
	Gray100:  "#f3f4f6",
	Gray200:  "#e5e7eb",
	Gray700:  "#374151",
	Gray900:  "#111827",
	Blue500:  "#3b82f6",
	Blue600:  "#2563eb",
	Green600: "#16a34a",
	Red600:   "#dc2626",
}
