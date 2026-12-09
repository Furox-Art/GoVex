package cli

import (
	"debug/pe"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestParseBuildTarget(t *testing.T) {
	cases := []struct {
		spec    string
		desktop bool
		want    BuildTarget
		wantErr bool
	}{
		{
			spec:    "",
			desktop: false,
			want:    BuildTarget{GOOS: runtime.GOOS, GOARCH: runtime.GOARCH, Desktop: false},
		},
		{
			spec:    "windows",
			desktop: false,
			want:    BuildTarget{GOOS: "windows", GOARCH: "amd64", Desktop: false},
		},
		{
			spec:    "windows/arm64",
			desktop: true,
			want:    BuildTarget{GOOS: "windows", GOARCH: "arm64", Desktop: true},
		},
		{
			spec:    "windows-desktop",
			desktop: false,
			want:    BuildTarget{GOOS: "windows", GOARCH: "amd64", Desktop: true},
		},
		{
			spec:    "windows-desktop/arm64",
			desktop: false,
			want:    BuildTarget{GOOS: "windows", GOARCH: "arm64", Desktop: true},
		},
		{
			spec:    "linux/arm64",
			desktop: false,
			want:    BuildTarget{GOOS: "linux", GOARCH: "arm64", Desktop: false},
		},
		{
			spec:    "macos",
			desktop: false,
			want:    BuildTarget{GOOS: "darwin", GOARCH: "arm64", Desktop: false},
		},
		{
			spec:    "solaris/sparc",
			wantErr: true,
		},
		{
			spec:    "windows/386",
			wantErr: true,
		},
	}

	for _, tc := range cases {
		got, err := ParseBuildTarget(tc.spec, tc.desktop)
		if tc.wantErr {
			if err == nil {
				t.Errorf("ParseBuildTarget(%q, %v) expected error, got %+v", tc.spec, tc.desktop, got)
			}
			continue
		}
		if err != nil {
			t.Errorf("ParseBuildTarget(%q, %v) unexpected error: %v", tc.spec, tc.desktop, err)
			continue
		}
		if tc.spec == "" {
			if got.Desktop != tc.want.Desktop || got.GOOS != tc.want.GOOS || got.GOARCH != tc.want.GOARCH {
				t.Errorf("empty spec = %+v, want %+v", got, tc.want)
			}
			continue
		}
		// On macOS host, "macos" picks host GOARCH
		if tc.spec == "macos" && runtime.GOOS == "darwin" {
			tc.want.GOARCH = runtime.GOARCH
		}
		if got != tc.want {
			t.Errorf("ParseBuildTarget(%q, %v) = %+v, want %+v", tc.spec, tc.desktop, got, tc.want)
		}
	}
}

func TestWindowsDesktopBuildRequiresDesktopICOAndEmbedsPE(t *testing.T) {
	repoRoot := detectGoXRepoRoot()
	studioSrc := filepath.Join(repoRoot, "examples", "studio")

	for _, arch := range []string{"amd64", "arm64"} {
		t.Run("windows_"+arch+"_desktop", func(t *testing.T) {
			tmpDir := t.TempDir()
			copyExampleDir(t, studioSrc, tmpDir)

			b, err := NewBuilder(tmpDir)
			if err != nil {
				t.Fatalf("NewBuilder: %v", err)
			}
			b.ForceEmbeddedSDK = true

			outExe := filepath.Join(tmpDir, "dist", "GoVexStudio.exe")
			_, err = b.BuildWithOptions(BuildOptions{
				OutputBin: outExe,
				Target:    BuildTarget{GOOS: "windows", GOARCH: arch, Desktop: true},
			})
			if err != nil {
				t.Fatalf("windows desktop build (%s) failed: %v", arch, err)
			}

			peFile, err := pe.Open(outExe)
			if err != nil {
				t.Fatalf("pe.Open(%s): %v", outExe, err)
			}
			defer peFile.Close()

			opt64, ok := peFile.OptionalHeader.(*pe.OptionalHeader64)
			if !ok {
				t.Fatalf("expected PE OptionalHeader64, got %T", peFile.OptionalHeader)
			}
			const imageSubsystemWindowsGUI = 2
			if opt64.Subsystem != imageSubsystemWindowsGUI {
				t.Errorf("PE Subsystem = %d, want %d (WINDOWS_GUI)", opt64.Subsystem, imageSubsystemWindowsGUI)
			}
			rsrc := peFile.Section(".rsrc")
			if rsrc == nil || rsrc.Size == 0 {
				t.Fatalf("expected non-empty .rsrc section embedding desktop.ico and version info")
			}

			mainBytes, _ := os.ReadFile(filepath.Join(b.WorkDir, "main.go"))
			if !strings.Contains(string(mainBytes), "desktop.Run(") {
				t.Fatalf("expected generated main.go to call desktop.Run, got:\n%s", string(mainBytes))
			}
		})
	}

	t.Run("missing_desktop_ico_errors", func(t *testing.T) {
		tmpDir := t.TempDir()
		copyExampleDir(t, studioSrc, tmpDir)
		_ = os.Remove(filepath.Join(tmpDir, "public", "desktop.ico"))

		b, err := NewBuilder(tmpDir)
		if err != nil {
			t.Fatal(err)
		}
		_, err = b.BuildWithOptions(BuildOptions{
			OutputBin: filepath.Join(tmpDir, "dist", "studio.exe"),
			Target:    BuildTarget{GOOS: "windows", GOARCH: "amd64", Desktop: true},
		})
		if err == nil || !strings.Contains(err.Error(), "desktop.ico") {
			t.Fatalf("expected explicit error requiring desktop.ico, got: %v", err)
		}
	})

	t.Run("corrupt_desktop_ico_errors", func(t *testing.T) {
		tmpDir := t.TempDir()
		copyExampleDir(t, studioSrc, tmpDir)
		_ = os.WriteFile(filepath.Join(tmpDir, "public", "desktop.ico"), []byte("not-an-ico"), 0o644)

		b, err := NewBuilder(tmpDir)
		if err != nil {
			t.Fatal(err)
		}
		_, err = b.BuildWithOptions(BuildOptions{
			OutputBin: filepath.Join(tmpDir, "dist", "studio.exe"),
			Target:    BuildTarget{GOOS: "windows", GOARCH: "amd64", Desktop: true},
		})
		if err == nil || !strings.Contains(err.Error(), "invalid .ico file") {
			t.Fatalf("expected invalid .ico error, got: %v", err)
		}
	})
}
