package cli

import (
	"os"
	"path/filepath"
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
