package lsp

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidateDocumentDiagnostics(t *testing.T) {
	dir := t.TempDir()
	_ = os.MkdirAll(filepath.Join(dir, "core", "components"), 0o755)
	_ = os.WriteFile(filepath.Join(dir, "_mod.gox"), []byte(`map {
    ui -> "./core/components/"
}`), 0o644)

	// Invalid alias typo in App.gox -> should emit E001
	diags := ValidateDocument(filepath.Join(dir, "core", "App.gox"), `mod app
from "uii" use { Header }
export component App() { return <div /> }
`)
	if !diags.ContainsCode("E001") {
		t.Fatalf("expected E001 diagnostic, got: %+v", diags)
	}

	// Reserved key in _mod.gox -> should emit E010
	modDiags := ValidateDocument(filepath.Join(dir, "_mod.gox"), `map { styles -> "./s/" }`)
	if !modDiags.ContainsCode("E010") {
		t.Fatalf("expected E010 diagnostic for _mod.gox, got: %+v", modDiags)
	}
}

func TestLSPStdioInitializeAndCompletion(t *testing.T) {
	dir := t.TempDir()
	uiDir := filepath.Join(dir, "core", "components")
	_ = os.MkdirAll(uiDir, 0o755)
	_ = os.WriteFile(filepath.Join(dir, "_mod.gox"), []byte(`map { ui -> "./core/components/" }`), 0o644)
	_ = os.WriteFile(filepath.Join(uiDir, "Header.gox"), []byte(`mod ui
export component Header() { return <h1 /> }
`), 0o644)

	appURI := "file://" + filepath.Join(dir, "core", "App.gox")

	var inBuf bytes.Buffer
	writeRPC := func(msg map[string]any) {
		b, _ := json.Marshal(msg)
		fmt.Fprintf(&inBuf, "Content-Length: %d\r\n\r\n%s", len(b), b)
	}

	writeRPC(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "initialize", "params": map[string]any{}})
	writeRPC(map[string]any{
		"jsonrpc": "2.0",
		"method":  "textDocument/didOpen",
		"params": map[string]any{
			"textDocument": map[string]any{
				"uri":  appURI,
				"text": "mod app\nfrom \"ui\" use { \nexport component App() { return <div /> }",
			},
		},
	})
	writeRPC(map[string]any{
		"jsonrpc": "2.0",
		"id":      2,
		"method":  "textDocument/completion",
		"params": map[string]any{
			"textDocument": map[string]any{"uri": appURI},
			"position":     map[string]any{"line": 1, "character": 16},
		},
	})
	writeRPC(map[string]any{"jsonrpc": "2.0", "method": "exit"})

	var outBuf bytes.Buffer
	srv := NewServer(&inBuf, &outBuf)
	if err := srv.Serve(); err != nil {
		t.Fatalf("Serve error: %v", err)
	}

	out := outBuf.String()
	if !strings.Contains(out, `"gox-lsp"`) {
		t.Errorf("expected initialize response with gox-lsp, got:\n%s", out)
	}
	if !strings.Contains(out, `"Header"`) {
		t.Errorf("expected completion item 'Header' from ui module, got:\n%s", out)
	}
}
