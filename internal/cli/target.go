package cli

import (
	"fmt"
	"runtime"
	"strings"
)

// BuildTarget describes the target OS, architecture, and packaging mode for `govex build`.
type BuildTarget struct {
	GOOS    string
	GOARCH  string
	Desktop bool
}

// BuildOptions configures a `govex build` pass.
type BuildOptions struct {
	OutputBin string
	DevMode   bool
	Target    BuildTarget
}

// ParseBuildTarget parses a `-t` / `--target` specification (e.g. "windows", "windows/arm64",
// "windows-desktop", "linux/amd64", "darwin/arm64") combined with `--desktop`.
func ParseBuildTarget(spec string, desktopFlag bool) (BuildTarget, error) {
	s := strings.ToLower(strings.TrimSpace(spec))
	if s == "" {
		return BuildTarget{
			GOOS:    runtime.GOOS,
			GOARCH:  runtime.GOARCH,
			Desktop: desktopFlag,
		}, nil
	}

	var out BuildTarget
	out.Desktop = desktopFlag

	switch s {
	case "windows-desktop", "win-desktop", "windows-desktop/amd64", "windows/amd64-desktop":
		out.GOOS = "windows"
		out.GOARCH = "amd64"
		out.Desktop = true
	case "windows-desktop/arm64", "win-desktop/arm64", "windows/arm64-desktop":
		out.GOOS = "windows"
		out.GOARCH = "arm64"
		out.Desktop = true
	case "windows", "win":
		out.GOOS = "windows"
		out.GOARCH = "amd64"
	case "linux":
		out.GOOS = "linux"
		out.GOARCH = "amd64"
	case "darwin", "macos", "mac":
		out.GOOS = "darwin"
		if runtime.GOOS == "darwin" {
			out.GOARCH = runtime.GOARCH
		} else {
			out.GOARCH = "arm64"
		}
	default:
		osPart, archPart, ok := strings.Cut(s, "/")
		if !ok || osPart == "" || archPart == "" {
			return BuildTarget{}, fmt.Errorf("invalid target %q (expected e.g. windows, windows/arm64, windows-desktop, linux/amd64, darwin/arm64)", spec)
		}
		if strings.HasSuffix(osPart, "-desktop") {
			out.Desktop = true
			osPart = strings.TrimSuffix(osPart, "-desktop")
		}
		if strings.HasSuffix(archPart, "-desktop") {
			out.Desktop = true
			archPart = strings.TrimSuffix(archPart, "-desktop")
		}
		switch osPart {
		case "win", "windows":
			out.GOOS = "windows"
		case "linux":
			out.GOOS = "linux"
		case "mac", "macos", "darwin":
			out.GOOS = "darwin"
		default:
			return BuildTarget{}, fmt.Errorf("unsupported target OS %q (supported: windows, linux, darwin)", osPart)
		}
		switch archPart {
		case "amd64", "x64", "x86_64":
			out.GOARCH = "amd64"
		case "arm64", "aarch64":
			out.GOARCH = "arm64"
		default:
			return BuildTarget{}, fmt.Errorf("unsupported target architecture %q (supported: amd64, arm64)", archPart)
		}
	}

	return out, nil
}

// IsCross reports whether the target OS or architecture differs from the host toolchain.
func (t BuildTarget) IsCross() bool {
	goos := t.GOOS
	if goos == "" {
		goos = runtime.GOOS
	}
	goarch := t.GOARCH
	if goarch == "" {
		goarch = runtime.GOARCH
	}
	return goos != runtime.GOOS || goarch != runtime.GOARCH
}

// String returns a human-readable description of the target.
func (t BuildTarget) String() string {
	goos := t.GOOS
	if goos == "" {
		goos = runtime.GOOS
	}
	goarch := t.GOARCH
	if goarch == "" {
		goarch = runtime.GOARCH
	}
	if t.Desktop {
		return goos + "/" + goarch + " (desktop)"
	}
	return goos + "/" + goarch
}
