# Styling and Responsive Design

GoVex provides four styling mechanisms, led by `govex/styles` — a typed, pure-Go styling system that compiles responsive breakpoints, pseudo-states, dark mode, and CSS container queries into native CSS with **zero JavaScript overhead**.

---

## Styling Approaches

1. **Typed Go styles (`import "govex/styles"`)**: Compose reusable, type-checked `styles.Style` structs directly in Go.
2. **Scoped CSS blocks (`@style(...)`)**: Embed plain CSS inside any `.gox` component or file header.
3. **External stylesheets (`from "css" use "app.css"`)**: Load `.css` files declared via `_mod.gox` aliases.
4. **Standard HTML `class="..."`**: Use any external or utility CSS class names normally.

---

## Responsive by Design (`govex/styles`)

When a `styles.Style` contains only static declarations, GoVex writes a plain inline `style="..."` attribute.

When a style defines any responsive rule, interactive state, dark-mode override, or container query (`HasRules() == true`), Vex and `pkg/runtime` automatically:

1. Compile all rules deterministically into a hashed class (`gx-<8-hex-chars>`) using SHA-256 (`CompileClass()`).
2. Emit `class="... gx-xxxxxxxx"` (merging cleanly with any existing `class` attribute and omitting inline `style` so CSS cascade overrides work cleanly).
3. Register the deduplicated stylesheet rules once per render pass and inject them into `<style id="gox-dynamic-styles">` during SSR and WebSocket DOM patches.

### Breakpoints, States, Dark Mode, and Container Queries

| Field | Generated CSS Target |
| --- | --- |
| `Sm *Style` | `@media (min-width: 640px) { .gx-... { ... } }` |
| `Md *Style` | `@media (min-width: 768px) { .gx-... { ... } }` |
| `Lg *Style` | `@media (min-width: 1024px) { .gx-... { ... } }` |
| `Xl *Style` | `@media (min-width: 1280px) { .gx-... { ... } }` |
| `Hover *Style` | `.gx-...:hover { ... }` |
| `Focus *Style` | `.gx-...:focus { ... }` |
| `Active *Style` | `.gx-...:active { ... }` |
| `Dark *Style` | `body.dark .gx-... { ... }` |
| `Container map[string]*Style` | `@container (min-width: ...) { .gx-... { ... } }` |

### Example

```go
cardContainer := styles.ContainerBox("card")

gridStyle := styles.AutoGrid("240px", styles.Px(16)).Merge(styles.Style{
    Padding: styles.Px(12),
    Md:      &styles.Style{Padding: styles.Px(24)},
    Lg:      &styles.Style{Padding: styles.Px(32)},
    Hover:   &styles.Style{Shadow: "0 10px 24px rgba(0, 0, 0, 0.08)"},
    Dark:    &styles.Style{Bg: styles.Colors.Gray900, Color: styles.Colors.White},
    Container: map[string]*styles.Style{
        "card 480px": {FlexDirection: "row"},
    },
})

headlineStyle := styles.Style{
    FontSize: styles.Fluid("1.5rem", "3vw", "2.75rem"),
}

layoutStyle := styles.Stack(styles.Px(16)) // column on mobile, row from md (768px)
```

---

## Built-in Helpers Reference

- **Layout helpers**:
  - `AutoGrid(minColWidth, gap string) Style` — generates `grid-template-columns: repeat(auto-fit, minmax(minColWidth, 1fr))`.
  - `Stack(gap string, fromBreakpoint ...string) Style` — vertical flex column by default, switching to row at `"sm"`, `"md"` (default), `"lg"`, or `"xl"`.
  - `Row(gap string) Style` — wrapping horizontal flex container.
  - `Col(gap string) Style` — vertical flex container.
  - `ContainerBox(name ...string) Style` — sets `container-type: inline-size` (and optional `container-name`).
- **Fluid & unit helpers**:
  - `Fluid(min, preferred, max string) string` — `clamp(min, preferred, max)`.
  - `Px(n int)`, `Rem(n float64)`, `Pct(n float64)`.
  - `EdgeAll(v string)`, `EdgeXY(vertical, horizontal string)`, `Border(widthPx int, color string)`.
- **Composition**:
  - `base.Merge(override Style) Style` — copy-with composition that recursively merges sub-styles (`Sm`, `Md`, `Lg`, `Xl`, `Hover`, `Focus`, `Active`, `Dark`, `Container`, and `Extra`).
- **Palette**: `styles.Colors` (`White`, `Black`, `Gray50`–`Gray900`, `Blue500`, `Blue600`, `Green600`, `Red600`).
- **Escape hatch**: `Extra map[string]string` accepts any standard CSS property name/value pair not covered by a typed field.
