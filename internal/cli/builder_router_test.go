package cli

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func copyExampleDir(t *testing.T, src, dst string) {
	t.Helper()
	err := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (d.Name() == ".gox" || d.Name() == ".git" || d.Name() == "dist") {
			return filepath.SkipDir
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
	if err != nil {
		t.Fatalf("copy %s -> %s: %v", src, dst, err)
	}
}

func TestStudioMultiPageRouterEmbeddedBuild(t *testing.T) {
	repoRoot := detectGoXRepoRoot()
	studioSrc := filepath.Join(repoRoot, "examples", "studio")

	tmpDir := t.TempDir()
	copyExampleDir(t, studioSrc, tmpDir)

	b, err := NewBuilder(tmpDir)
	if err != nil {
		t.Fatalf("NewBuilder: %v", err)
	}
	b.ForceEmbeddedSDK = true

	outBin := filepath.Join(tmpDir, "dist", "studio")
	stats, err := b.Build(outBin, false)
	if err != nil {
		t.Fatalf("Build(examples/studio, ForceEmbeddedSDK=true) failed: %v", err)
	}
	if stats.GoxCompiled < 10 {
		t.Fatalf("expected >= 10 compiled .gox files in studio example, got %d", stats.GoxCompiled)
	}

	// Verify embedded static asset was staged into .gox/_static/favicon.svg
	if _, err := os.Stat(filepath.Join(b.WorkDir, "_static", "favicon.svg")); err != nil {
		t.Fatalf("expected staged static asset .gox/_static/favicon.svg: %v", err)
	}
	if _, err := os.Stat(outBin); err != nil {
		t.Fatalf("expected output binary at %s: %v", outBin, err)
	}
}

func TestLandingSingleAppBackwardCompatibility(t *testing.T) {
	repoRoot := detectGoXRepoRoot()
	landingSrc := filepath.Join(repoRoot, "examples", "landing")

	tmpDir := t.TempDir()
	copyExampleDir(t, landingSrc, tmpDir)

	b, err := NewBuilder(tmpDir)
	if err != nil {
		t.Fatalf("NewBuilder: %v", err)
	}
	outBin := filepath.Join(tmpDir, "dist", "landing")
	if _, err := b.Build(outBin, false); err != nil {
		t.Fatalf("Build(examples/landing) failed: %v", err)
	}
}
