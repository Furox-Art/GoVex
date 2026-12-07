package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunCompileResolvesRootModFileForNestedFiles(t *testing.T) {
	dir := t.TempDir()
	coreDir := filepath.Join(dir, "core")
	uiDir := filepath.Join(coreDir, "components")
	if err := os.MkdirAll(uiDir, 0o755); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(dir, "_mod.gox"), []byte(`map {
	root -> "./core/App.gox"
	ui   -> "./core/components/"
}
`), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(uiDir, "Header.gox"), []byte(`mod ui

export component Header(title string) {
	return <header>{title}</header>
}
`), 0o644); err != nil {
		t.Fatal(err)
	}

	appFile := filepath.Join(coreDir, "App.gox")
	if err := os.WriteFile(appFile, []byte(`mod app

from "ui" use { Header }

export component App() {
	return <Header title="GoVex" />
}
`), 0o644); err != nil {
		t.Fatal(err)
	}

	// Run from project root with nested relative path `core/App.gox`
	prevWD, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(prevWD) }()

	outDir := filepath.Join(dir, "out")
	if err := runCompile(filepath.Join("core", "App.gox"), outDir, false); err != nil {
		t.Fatalf("runCompile nested file failed: %v", err)
	}

	genPath := filepath.Join(outDir, "app", "app_gox.go")
	genBytes, err := os.ReadFile(genPath)
	if err != nil {
		t.Fatalf("expected generated file at %s: %v", genPath, err)
	}
	code := string(genBytes)
	if !strings.Contains(code, `ui "__gox_internal__/gen/ui"`) || !strings.Contains(code, `ui.NewHeader(ctx, "GoVex")`) {
		t.Fatalf("expected resolved ui.NewHeader import and call, got:\n%s", code)
	}

	// Also verify stdout compilation works from inside a nested directory
	if err := os.Chdir(coreDir); err != nil {
		t.Fatal(err)
	}
	if err := runCompile("App.gox", "", true); err != nil {
		t.Fatalf("runCompile --stdout from nested dir failed: %v", err)
	}
}

func TestRunCompileStandaloneWithoutModFile(t *testing.T) {
	dir := t.TempDir()
	srcPath := filepath.Join(dir, "App.gox")
	if err := os.WriteFile(srcPath, []byte(`mod app

export component App() {
	return <h1>Standalone</h1>
}
`), 0o644); err != nil {
		t.Fatal(err)
	}

	outDir := filepath.Join(dir, "out")
	if err := runCompile(srcPath, outDir, false); err != nil {
		t.Fatalf("runCompile standalone failed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(outDir, "app", "app_gox.go")); err != nil {
		t.Fatalf("expected standalone generated file: %v", err)
	}
}
