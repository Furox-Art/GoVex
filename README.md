# GoX

GoX is an experimental, Go-first full-stack web UI framework built around **Vex**, a custom `.gox` to `.go` compiler. It compiles single-file Go components into a standalone native binary with **zero Node.js**, **zero external runtime dependencies**, and **zero bundler**.

> Live demo project repository: **[github.com/newoxanamerym/GoXDemo](https://github.com/newoxanamerym/GoXDemo)**

---

## Why GoX

- **Single-file `.gox` components compiled to Go**: Templates compile via Vex into plain Go functions writing directly to `io.Writer`.
- **Zero boilerplate**: No `main.go`, `package.json`, or Vite/Webpack pipeline required. `gox build` embeds the server, runtime, and UI into one standalone binary.
- **Zero external runtime dependencies**: The CLI, Vex compiler, RFC 6455 WebSocket server, `gox/styles` engine, and LSP server use only the Go standard library.
- **Three explicit `@` boundaries**:
  - `@go(...)`: Native Go control flow (`for`, `if`, `switch`) embedded directly in HTML markup.
  - `@js(...)` / `@js[T](...)`: Explicit browser interop with mandatory `$var` Go-to-JS injection (preventing accidental server data leaks).
  - `@style(...)` / `from "css" use "..."`: Scoped or global native CSS injected automatically.
- **Responsive by Design (`gox/styles`)**: Flutter-inspired typed Go structs supporting `Sm`, `Md`, `Lg`, `Xl` breakpoints, `Hover`, `Focus`, `Active`, `Dark`, `@container` queries, and layout helpers (`AutoGrid`, `Stack`, `Fluid`) — compiled into deduplicated native CSS with **zero JavaScript overhead**.
- **Built-in IDE & Dev Tooling**: Hot-reload proxy (`gox dev`) with a browser error overlay, plus a built-in LSP backed by `gopls` and a VS Code extension (`gox_ext.vsix`).

---

## Quick Example

```go
mod app

import (
    "strconv"
    "gox/styles"
)

export component App() {
    state count = 0

    cardStyle := styles.Style{
        MaxWidth: "460px",
        Margin:   "40px auto",
        Padding:  styles.Px(20),
        Radius:   styles.Px(12),
        Border:   styles.Border(1, styles.Colors.Gray200),
        Bg:       styles.Colors.White,
        Md:       &styles.Style{Padding: styles.Px(32)},
        Dark:     &styles.Style{Bg: styles.Colors.Gray900, Color: styles.Colors.White},
    }

    btnStyle := styles.Style{
        Padding: styles.EdgeXY(styles.Px(10), styles.Px(16)),
        Radius:  styles.Px(8),
        Border:  "0",
        Bg:      styles.Colors.Blue600,
        Color:   styles.Colors.White,
        Cursor:  "pointer",
        Hover:   &styles.Style{Bg: styles.Colors.Blue500},
    }

    onIncrement := func() {
        count++
    }

    return (
        <main style={cardStyle}>
            <h1>GoX Counter</h1>
            <p>Current value: {strconv.Itoa(count)}</p>
            <button style={btnStyle} type="button" onClick={onIncrement}>Increment</button>
        </main>
    )
}
```

---

## Quick Start

### 1. Install GoX CLI

Download a prebuilt standalone binary for Linux, macOS, or Windows from Releases, or build directly from source (Go 1.22+):

```bash
git clone https://github.com/newoxanamerym/GoX.git
cd GoX
go build -o gox ./cmd/gox
```

### 2. Run the Example App

```bash
go run ./cmd/gox dev examples/taskboard --port 3000
```

Build a production standalone binary:

```bash
go run ./cmd/gox build examples/taskboard -o dist/taskboard
./dist/taskboard
```

For a dedicated walkthrough and precompiled demo project, see **[github.com/newoxanamerym/GoXDemo](https://github.com/newoxanamerym/GoXDemo)**.

---

## Documentation

| Document | Topic |
| --- | --- |
| [Getting Started](docs/getting-started.md) | Installation, CLI commands, project layout, and VS Code setup |
| [Syntax and Imports](docs/syntax-and-imports.md) | `.gox` structure, `_mod.gox`, `@go`/`@js`/`@style`, reactivity, diagnostics |
| [Styling and Responsive Design](docs/styling-and-responsive.md) | `gox/styles`, breakpoints, states, container queries, zero-JS CSS pipeline |
| [Architecture](docs/architecture.md) | Compiler pipeline, embedded SDK, runtime reconciliation, WebSocket & LSP design |

---

## Project Status & Contributing

GoX is **early-stage and experimental**. APIs and syntax may evolve based on real-world usage and contributor feedback.

- Contributions are welcome: read [CONTRIBUTING.md](CONTRIBUTING.md) for the codebase map, testing instructions (`go test -count=1 -race ./...`), and open improvement areas.
- Licensed under the [MIT License](LICENSE).
