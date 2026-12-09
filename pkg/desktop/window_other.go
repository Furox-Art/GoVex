//go:build !windows

package desktop

import (
	"errors"
	"os"
	"os/exec"
	"runtime"
	"strconv"
)

func openWindow(url string, opts Options) error {
	bin := findUnixAppBrowser()
	if bin == "" {
		return errors.New("no Chromium-based browser (chromium, google-chrome, microsoft-edge, brave) found on PATH for desktop app mode")
	}

	profileDir, err := os.MkdirTemp("", "govex-desktop-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(profileDir)

	args := []string{
		"--app=" + url,
		"--user-data-dir=" + profileDir,
		"--window-size=" + strconv.Itoa(opts.Width) + "," + strconv.Itoa(opts.Height),
		"--no-first-run",
		"--no-default-browser-check",
	}
	return exec.Command(bin, args...).Run()
}

func findUnixAppBrowser() string {
	if runtime.GOOS == "darwin" {
		macApps := []string{
			"/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge",
			"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
			"/Applications/Brave Browser.app/Contents/MacOS/Brave Browser",
			"/Applications/Chromium.app/Contents/MacOS/Chromium",
		}
		for _, p := range macApps {
			if info, err := os.Stat(p); err == nil && !info.IsDir() {
				return p
			}
		}
	}
	for _, name := range []string{
		"microsoft-edge",
		"microsoft-edge-stable",
		"google-chrome",
		"google-chrome-stable",
		"chromium",
		"chromium-browser",
		"brave-browser",
	} {
		if p, err := exec.LookPath(name); err == nil {
			return p
		}
	}
	return ""
}
