package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBuilderIncrementalAndProdBuild(t *testing.T) {
	helloDir := filepath.Join("..", "..", "examples", "hello")
	b, err := NewBuilder(helloDir)
	if err != nil {
		t.Fatalf("NewBuilder: %v", err)
	}

	// First pass compiles Hello.gox
	compiled, skipped, _, err := b.CompileGox()
	if err != nil {
		t.Fatalf("CompileGox pass 1: %v", err)
	}
	if compiled != 1 || skipped != 0 {
		t.Fatalf("pass 1: compiled=%d skipped=%d, want 1/0", compiled, skipped)
	}

	// Second pass skips unchanged Hello.gox via SHA-256 hash cache
	compiled, skipped, _, err = b.CompileGox()
	if err != nil {
		t.Fatalf("CompileGox pass 2: %v", err)
	}
	if compiled != 0 || skipped != 1 {
		t.Fatalf("pass 2: compiled=%d skipped=%d, want 0/1", compiled, skipped)
	}

	// Full production single-binary build
	outBin := filepath.Join(t.TempDir(), "hello-prod")
	stats, err := b.Build(outBin, false)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	info, err := os.Stat(stats.OutputPath)
	if err != nil || info.Size() == 0 {
		t.Fatalf("expected non-empty output binary at %s, err=%v", stats.OutputPath, err)
	}
}

func TestZeroBoilerplateCoreAppBuild(t *testing.T) {
	dir := t.TempDir()
	coreDir := filepath.Join(dir, "core")
	if err := os.MkdirAll(coreDir, 0o755); err != nil {
		t.Fatal(err)
	}

	appSrc := `mod app

import ("fmt")

export component App() {
    msg := fmt.Sprintf("hello %s", "gox")
    return (
        <div class="main">
            <h1>{msg}</h1>
        </div>
    )
}
`
	if err := os.WriteFile(filepath.Join(coreDir, "App.gox"), []byte(appSrc), 0o644); err != nil {
		t.Fatal(err)
	}

	b, err := NewBuilder(dir)
	if err != nil {
		t.Fatalf("NewBuilder: %v", err)
	}
	if b.HasCustomMain {
		t.Fatalf("expected HasCustomMain=false")
	}

	outBin := filepath.Join(dir, "dist", "app")
	stats, err := b.Build(outBin, false)
	if err != nil {
		t.Fatalf("zero-boilerplate Build failed: %v", err)
	}
	if _, err := os.Stat(stats.OutputPath); err != nil {
		t.Fatalf("missing output binary: %v", err)
	}
	// Ensure no `gen/` folder polluted the project root!
	if _, err := os.Stat(filepath.Join(dir, "gen")); !os.IsNotExist(err) {
		t.Fatalf("expected NO root gen/ folder; generated files must live inside .gox/")
	}
}

func TestProjectWithOptionalUserGoMod(t *testing.T) {
	dir := t.TempDir()
	_ = os.MkdirAll(filepath.Join(dir, "core"), 0o755)
	_ = os.MkdirAll(filepath.Join(dir, "services"), 0o755)

	// User's root go.mod
	_ = os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module mytestapp\n\ngo 1.24\n"), 0o644)

	// User's pure Go backend package
	_ = os.WriteFile(filepath.Join(dir, "services", "greeter.go"), []byte(`package services

func Greeting() string { return "Hello from Go backend!" }
`), 0o644)

	// User's core/App.gox importing their own Go package
	_ = os.WriteFile(filepath.Join(dir, "core", "App.gox"), []byte(`mod app

import (
    "mytestapp/services"
)

export component App() {
    msg := services.Greeting()
    return (
        <div><h1>{msg}</h1></div>
    )
}
`), 0o644)

	b, err := NewBuilder(dir)
	if err != nil {
		t.Fatalf("NewBuilder: %v", err)
	}
	outBin := filepath.Join(dir, "dist", "mytestapp")
	if _, err := b.Build(outBin, false); err != nil {
		t.Fatalf("Build with user go.mod failed: %v", err)
	}
	if _, err := os.Stat(outBin); err != nil {
		t.Fatalf("missing built binary: %v", err)
	}
}

func TestRenderErrorOverlayHTML(t *testing.T) {
	htmlOut := RenderErrorOverlayHTML("Go Build Error", "core/App.gox:7: undefined: <script>bad</script>")
	if !strings.Contains(htmlOut, "Go Build Error") {
		t.Fatalf("overlay missing stage title")
	}
	if strings.Contains(htmlOut, "<script>bad</script>") {
		t.Fatalf("overlay did not escape HTML in error message")
	}
	if !strings.Contains(htmlOut, "/_gox/dev-status") {
		t.Fatalf("overlay missing auto-reload polling script")
	}
}

func TestEmbeddedSDKStandaloneBuild(t *testing.T) {
	dir := t.TempDir()
	coreDir := filepath.Join(dir, "core")
	_ = os.MkdirAll(coreDir, 0o755)

	src := `mod App

import (
    "fmt"
    "gox/styles"
)

@style(
    .main { padding: 1rem; }
)

export component App() {
    msg := fmt.Sprintf("Hello %s", "Portable GoX")
    st := styles.Style{Bg: styles.Colors.Blue600, Color: styles.Colors.White}
    return (
        <div style={st} class="main"><h1>{msg}</h1></div>
    )
}
`
	if err := os.WriteFile(filepath.Join(coreDir, "App.gox"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}

	b, err := NewBuilder(dir)
	if err != nil {
		t.Fatalf("NewBuilder: %v", err)
	}
	b.ForceEmbeddedSDK = true

	outBin := filepath.Join(dir, "dist", "portable-app")
	if _, err := b.Build(outBin, false); err != nil {
		t.Fatalf("standalone embedded SDK Build failed: %v", err)
	}

	goModBytes, err := os.ReadFile(filepath.Join(dir, ".gox", "go.mod"))
	if err != nil {
		t.Fatalf("read .gox/go.mod: %v", err)
	}
	goModStr := string(goModBytes)
	if !strings.Contains(goModStr, "replace github.com/newoxanamerym/GoX => ./_sdk") {
		t.Fatalf("expected ./_sdk replace in .gox/go.mod, got:\n%s", goModStr)
	}
	if _, err := os.Stat(outBin); err != nil {
		t.Fatalf("missing standalone output binary: %v", err)
	}
}
