package cli

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/newoxanamerym/GoX/internal/modfile"
	"github.com/newoxanamerym/GoX/internal/vex"
)

// BuildStats reports timings and counts from a Vex + Go build pass.
type BuildStats struct {
	GoxCompiled int
	GoxSkipped  int
	VexTime     time.Duration
	GoBuildTime time.Duration
	OutputPath  string
}

// Builder performs incremental Vex transpilation and Go compilation for a GoX project.
type Builder struct {
	ProjectDir string
	GenDir     string
	hashes     map[string]string
}

// NewBuilder creates a Builder rooted at projectDir.
// Generated Go files are written to `<projectDir>/gen` so standard Go packages can import them cleanly.
func NewBuilder(projectDir string) (*Builder, error) {
	abs, err := filepath.Abs(projectDir)
	if err != nil {
		return nil, err
	}
	return &Builder{
		ProjectDir: abs,
		GenDir:     filepath.Join(abs, "gen"),
		hashes:     make(map[string]string),
	}, nil
}

// CompileGox scans ProjectDir for `.gox` files and compiles only those whose content changed.
func (b *Builder) CompileGox() (compiled int, skipped int, elapsed time.Duration, err error) {
	start := time.Now()
	err = filepath.WalkDir(b.ProjectDir, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			name := d.Name()
			if name == ".git" || name == ".gox" || name == "node_modules" || name == "dist" || name == "gen" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(d.Name(), ".gox") || d.Name() == modfile.FileName {
			return nil
		}

		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(data)
		hash := hex.EncodeToString(sum[:])

		if b.hashes[path] == hash {
			skipped++
			return nil
		}

		if _, err := vex.CompileFile(path, b.GenDir, vex.DefaultOptions()); err != nil {
			return err
		}
		b.hashes[path] = hash
		compiled++
		return nil
	})
	elapsed = time.Since(start)
	return compiled, skipped, elapsed, err
}

// Build runs incremental Vex compilation followed by `go build`.
// When devMode is true, uses `-gcflags="-N -l"` for fastest incremental rebuilds.
// When devMode is false (production `gox build`), strips debug info (`-ldflags="-s -w" -trimpath`).
func (b *Builder) Build(outputBin string, devMode bool) (BuildStats, error) {
	var stats BuildStats
	compiled, skipped, vexDur, err := b.CompileGox()
	if err != nil {
		return stats, err
	}
	stats.GoxCompiled = compiled
	stats.GoxSkipped = skipped
	stats.VexTime = vexDur

	if !filepath.IsAbs(outputBin) {
		outputBin = filepath.Join(b.ProjectDir, outputBin)
	}
	if err := os.MkdirAll(filepath.Dir(outputBin), 0o755); err != nil {
		return stats, err
	}

	args := []string{"build"}
	if devMode {
		args = append(args, `-gcflags=-N -l`)
	} else {
		args = append(args, "-trimpath", `-ldflags=-s -w`)
	}
	args = append(args, "-o", outputBin, ".")

	goStart := time.Now()
	cmd := exec.Command("go", args...)
	cmd.Dir = b.ProjectDir
	out, err := cmd.CombinedOutput()
	stats.GoBuildTime = time.Since(goStart)
	stats.OutputPath = outputBin
	if err != nil {
		return stats, fmt.Errorf("go build failed:\n%s", strings.TrimSpace(string(out)))
	}
	return stats, nil
}
