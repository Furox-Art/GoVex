package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// InitOptions configures project scaffolding via InitProject.
type InitOptions struct {
	Dir      string
	Template string // "app" (default) or "minimal"
	Force    bool
}

// InitResult reports the directory, template, module name, and files created.
type InitResult struct {
	Dir      string
	Template string
	Module   string
	Files    []string
}

type scaffoldFile struct {
	relPath string
	content string
}

// InitProject scaffolds a new GoVex starter project inside opts.Dir.
func InitProject(opts InitOptions) (*InitResult, error) {
	dir := strings.TrimSpace(opts.Dir)
	if dir == "" {
		dir = "."
	}
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}

	if info, statErr := os.Stat(absDir); statErr == nil && !info.IsDir() {
		return nil, fmt.Errorf("target path %q exists and is not a directory", opts.Dir)
	}

	tmpl := strings.ToLower(strings.TrimSpace(opts.Template))
	if tmpl == "" {
		tmpl = "app"
	}

	baseName := filepath.Base(absDir)
	modName := sanitizeModuleName(baseName)
	appTitle := humanizeAppTitle(baseName)

	var files []scaffoldFile
	switch tmpl {
	case "app":
		files = buildAppTemplate(modName, appTitle)
	case "minimal":
		files = buildMinimalTemplate(modName, appTitle)
	default:
		return nil, fmt.Errorf("unknown template %q (valid: \"app\", \"minimal\")", opts.Template)
	}

	if !opts.Force {
		if conflicts := findScaffoldConflicts(absDir, files); len(conflicts) > 0 {
			return nil, fmt.Errorf("refusing to overwrite existing file(s): %s (pass --force to overwrite)", strings.Join(conflicts, ", "))
		}
	}

	if err := os.MkdirAll(absDir, 0o755); err != nil {
		return nil, err
	}

	written := make([]string, 0, len(files))
	for _, f := range files {
		target := filepath.Join(absDir, filepath.FromSlash(f.relPath))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return nil, err
		}
		if err := os.WriteFile(target, []byte(f.content), 0o644); err != nil {
			return nil, err
		}
		written = append(written, f.relPath)
	}

	return &InitResult{
		Dir:      absDir,
		Template: tmpl,
		Module:   modName,
		Files:    written,
	}, nil
}

func findScaffoldConflicts(absDir string, files []scaffoldFile) []string {
	candidates := make(map[string]struct{}, len(files)+3)
	for _, f := range files {
		candidates[f.relPath] = struct{}{}
	}
	for _, sentinel := range []string{"_mod.gox", "_app.gox", "core/App.gox"} {
		candidates[sentinel] = struct{}{}
	}

	var conflicts []string
	for rel := range candidates {
		target := filepath.Join(absDir, filepath.FromSlash(rel))
		if _, err := os.Stat(target); err == nil {
			conflicts = append(conflicts, rel)
		}
	}
	slices.Sort(conflicts)
	return conflicts
}

func sanitizeModuleName(base string) string {
	var b strings.Builder
	prevDash := false
	for _, r := range strings.ToLower(base) {
		switch {
		case (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '.' || r == '_' || r == '-':
			b.WriteRune(r)
			prevDash = false
		default:
			if !prevDash && b.Len() > 0 {
				b.WriteByte('-')
				prevDash = true
			}
		}
	}
	name := strings.Trim(b.String(), "-.")
	if name == "" || name[0] < 'a' || name[0] > 'z' {
		return "govex-app"
	}
	return name
}

func humanizeAppTitle(base string) string {
	parts := strings.FieldsFunc(base, func(r rune) bool {
		return r == '-' || r == '_' || r == '.' || r == ' '
	})
	words := make([]string, 0, len(parts))
	for _, p := range parts {
		if p == "" {
			continue
		}
		words = append(words, strings.ToUpper(p[:1])+p[1:])
	}
	if len(words) == 0 {
		return "GoVex App"
	}
	return strings.Join(words, " ")
}

func buildAppTemplate(modName, appTitle string) []scaffoldFile {
	return []scaffoldFile{
		{
			relPath: ".gitignore",
			content: ".gox/\ndist/\n*.exe\n",
		},
		{
			relPath: "go.mod",
			content: fmt.Sprintf("module %s\n\ngo 1.22\n", modName),
		},
		{
			relPath: "_mod.gox",
			content: `// _mod.gox
map {
    root    -> "./_app.gox"
    layouts -> "./core/layouts/"
    pages   -> "./core/pages/"
}
`,
		},
		{
			relPath: "_app.gox",
			content: fmt.Sprintf(`mod __app__

from "layouts" use { Main }
from "pages"   use { Home, About, NotFound }

app {
    lang          = "en"
    title         = %q
    titleTemplate = %q
    src           = "./core"
    static        = "./public"
    // "none" (default), "fade", or "slide"
    transitions   = "none"

    head (
        <link rel="icon" href="/favicon.svg" />
        <meta name="description" content="Built with GoVex: 100%% pure Go fullstack UI." />
    )
}

routes {
    layout Main

    "/"      -> Home
    "/about" -> About
    _        -> NotFound
}
`, appTitle, "%s | "+appTitle),
		},
		{
			relPath: "public/favicon.svg",
			content: `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 32 32">
  <rect width="32" height="32" rx="8" fill="#171c18" />
  <path d="M21 12.5A6 6 0 1 0 22 16h-5.5" fill="none" stroke="#8fb89a" stroke-width="2.6" stroke-linecap="round" stroke-linejoin="round" />
</svg>
`,
		},
		{
			relPath: "core/theme/styles.go",
			content: `package theme

import goxstyles "github.com/newoxanamerym/GoVex/pkg/styles"

// Keeping design tokens and reusable styles in a dedicated Go package keeps .gox components clean and readable.
var (
	Shell = goxstyles.Style{
		MinHeight:  "100vh",
		Margin:     "-8px",
		Padding:    "0 0 40px",
		Bg:         "#f6f7f9",
		Color:      "#18201b",
		FontFamily: "system-ui, -apple-system, sans-serif",
		Dark:       &goxstyles.Style{Bg: "#121714", Color: "#edf2ed"},
	}
	Header = goxstyles.Style{
		Display:        "flex",
		FlexWrap:       "wrap",
		AlignItems:     "center",
		JustifyContent: "space-between",
		Gap:            "12px",
		Width:          "calc(100% - 32px)",
		MaxWidth:       "920px",
		Margin:         "16px auto 0",
		Padding:        "12px 18px",
		Border:         "1px solid rgba(24,32,27,.1)",
		Radius:         "12px",
		Bg:             "#ffffff",
		Dark:           &goxstyles.Style{Border: "1px solid rgba(255,255,255,.1)", Bg: "#1b221e"},
	}
	Brand = goxstyles.Style{
		FontWeight: "700",
		FontSize:   "18px",
		Color:      "#18201b",
		Extra:      map[string]string{"text-decoration": "none"},
		Dark:       &goxstyles.Style{Color: "#edf2ed"},
	}
	Nav = goxstyles.Style{
		Display:    "flex",
		AlignItems: "center",
		Gap:        "8px",
	}
	Link = goxstyles.Style{
		Padding:    "6px 12px",
		Radius:     "8px",
		Color:      "#355c40",
		FontSize:   "14px",
		FontWeight: "600",
		Extra:      map[string]string{"text-decoration": "none"},
		Dark:       &goxstyles.Style{Color: "#b8d4be"},
	}
	ActiveLink = Link.Merge(goxstyles.Style{
		Bg:    "#315a3b",
		Color: "#ffffff",
		Dark:  &goxstyles.Style{Bg: "#4c8a5a", Color: "#ffffff"},
	})
	ThemeBtn = goxstyles.Style{
		Padding: "6px 10px",
		Border:  "1px solid rgba(49,90,59,.24)",
		Radius:  "8px",
		Bg:      "transparent",
		Color:   "#315a3b",
		Cursor:  "pointer",
		Dark:    &goxstyles.Style{Border: "1px solid rgba(255,255,255,.18)", Color: "#d4e3d7"},
	}
	Main = goxstyles.Style{
		Width:    "calc(100% - 32px)",
		MaxWidth: "920px",
		Margin:   "24px auto 0",
	}
	Card = goxstyles.Style{
		Padding: "28px",
		Radius:  "12px",
		Border:  "1px solid rgba(24,32,27,.1)",
		Bg:      "#ffffff",
		Dark:    &goxstyles.Style{Border: "1px solid rgba(255,255,255,.1)", Bg: "#1b221e"},
	}
	CenterCard = Card.Merge(goxstyles.Style{
		Padding:   "32px",
		TextAlign: "center",
	})
	Row = goxstyles.Style{
		Display:    "flex",
		FlexWrap:   "wrap",
		AlignItems: "center",
		Gap:        "10px",
		Margin:     "16px 0 0",
	}
	Btn = goxstyles.Style{
		Padding:    "8px 14px",
		Radius:     "8px",
		Border:     "0",
		Bg:         "#315a3b",
		Color:      "#ffffff",
		FontWeight: "600",
		Cursor:     "pointer",
	}
	GhostBtn = goxstyles.Style{
		Padding:    "8px 14px",
		Radius:     "8px",
		Border:     "1px solid rgba(49,90,59,.28)",
		Bg:         "transparent",
		Color:      "#315a3b",
		FontWeight: "600",
		Cursor:     "pointer",
		Extra:      map[string]string{"text-decoration": "none"},
		Dark:       &goxstyles.Style{Border: "1px solid rgba(255,255,255,.2)", Color: "#d4e3d7"},
	}
)
`,
		},
		{
			relPath: "core/layouts/Main.gox",
			content: fmt.Sprintf(`mod layouts

import (
    "govex/router"
    "%s/core/theme"
)

export component Main() {
    return (
        <div style={theme.Shell}>
            <header style={theme.Header}>
                <router.Link to="/" style={theme.Brand}>%s</router.Link>
                <nav style={theme.Nav}>
                    <router.Link to="/" style={theme.Link} activeStyle={theme.ActiveLink}>Home</router.Link>
                    <router.Link to="/about" style={theme.Link} activeStyle={theme.ActiveLink}>About</router.Link>
                    <button type="button" style={theme.ThemeBtn} onClick={@js(document.body.classList.toggle("dark"))}>Theme</button>
                </nav>
            </header>
            <main style={theme.Main}>
                <router.Outlet />
            </main>
        </div>
    )
}
`, modName, appTitle),
		},
		{
			relPath: "core/pages/Home.gox",
			content: fmt.Sprintf(`mod pages

import (
    "govex/router"
    "%s/core/theme"
)

export component Home(nav *router.Nav) {
    nav.SetTitle("Home")
    state count = 0

    return (
        <section style={theme.Card}>
            <h1>Welcome to %s</h1>
            <p>Fullstack Go-First UI compiled with Vex. Edit <code>core/pages/Home.gox</code> or customize <code>core/theme/styles.go</code>.</p>
            <div style={theme.Row}>
                <button type="button" style={theme.Btn} onClick={() => count--}>-1</button>
                <span>Count: <strong>{count}</strong></span>
                <button type="button" style={theme.Btn} onClick={() => count++}>+1</button>
                <button type="button" style={theme.GhostBtn} onClick={() => count = 0}>Reset</button>
                <router.Link to="/about" style={theme.GhostBtn}>About page</router.Link>
            </div>
        </section>
    )
}
`, modName, appTitle),
		},
		{
			relPath: "core/pages/About.gox",
			content: fmt.Sprintf(`mod pages

import (
    "govex/router"
    "%s/core/theme"
)

export component About(nav *router.Nav) {
    nav.SetTitle("About")

    return (
        <section style={theme.Card}>
            <h1>About %s</h1>
            <p>Current route: <code>{nav.Path()}</code></p>
            <p>Routes and HTML metadata are configured in <code>_app.gox</code>.</p>
            <router.Link to="/">Back home</router.Link>
        </section>
    )
}
`, modName, appTitle),
		},
		{
			relPath: "core/pages/NotFound.gox",
			content: fmt.Sprintf(`mod pages

import (
    "govex/router"
    "%s/core/theme"
)

export component NotFound(nav *router.Nav) {
    nav.SetTitle("Page not found")

    return (
        <section style={theme.CenterCard}>
            <h1>404 - Page Not Found</h1>
            <p>No route matched <code>{nav.Path()}</code>.</p>
            <router.Link to="/">Back home</router.Link>
        </section>
    )
}
`, modName),
		},
	}
}

func buildMinimalTemplate(modName, appTitle string) []scaffoldFile {
	return []scaffoldFile{
		{
			relPath: ".gitignore",
			content: ".gox/\ndist/\n*.exe\n",
		},
		{
			relPath: "go.mod",
			content: fmt.Sprintf("module %s\n\ngo 1.22\n", modName),
		},
		{
			relPath: "_mod.gox",
			content: `// _mod.gox
map {
    root -> "./core/App.gox"
    css  -> "./core/styles/"
}
`,
		},
		{
			relPath: "core/App.gox",
			content: fmt.Sprintf(`mod app

from "css" use "app.css"

export component App() {
    state count = 0

    return (
        <main class="container">
            <section class="card">
                <h1>%s</h1>
                <p class="subtitle">Minimal GoVex starter powered by pure Go and external CSS.</p>
                <div class="row">
                    <button type="button" onClick={() => count--}>-1</button>
                    <span class="count">{count}</span>
                    <button type="button" onClick={() => count++}>+1</button>
                    <button type="button" class="ghost" onClick={() => count = 0}>Reset</button>
                    <button type="button" class="ghost" onClick={@js(document.body.classList.toggle("dark"))}>Theme</button>
                </div>
            </section>
        </main>
    )
}
`, appTitle),
		},
		{
			relPath: "core/styles/app.css",
			content: `* { box-sizing: border-box; }
body {
    margin: 0;
    padding: 2.5rem 1.25rem;
    font-family: system-ui, -apple-system, sans-serif;
    background: #f6f7f9;
    color: #18201b;
}
body.dark {
    background: #121714;
    color: #edf2ed;
}
.container {
    max-width: 680px;
    margin: 0 auto;
}
.card {
    background: #ffffff;
    border: 1px solid rgba(24, 32, 27, 0.1);
    border-radius: 12px;
    padding: 1.75rem;
}
body.dark .card {
    background: #1b221e;
    border-color: rgba(255, 255, 255, 0.1);
}
.subtitle {
    opacity: 0.78;
    margin-bottom: 1.25rem;
}
.row {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 0.65rem;
}
.count {
    min-width: 2rem;
    text-align: center;
    font-weight: 700;
    font-size: 1.25rem;
}
button {
    padding: 0.5rem 0.9rem;
    border-radius: 8px;
    border: none;
    background: #315a3b;
    color: #ffffff;
    font-weight: 600;
    cursor: pointer;
}
button.ghost {
    background: transparent;
    color: #315a3b;
    border: 1px solid rgba(49, 90, 59, 0.28);
}
body.dark button.ghost {
    color: #d4e3d7;
    border-color: rgba(255, 255, 255, 0.2);
}
`,
		},
	}
}
