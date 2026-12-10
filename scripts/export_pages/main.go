package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const staticPagesShim = `<script>(function(){document.querySelectorAll("[data-gox-js-click]").forEach(function(el){el.addEventListener("click",function(){var code=el.getAttribute("data-gox-js-click");if(!code)return;try{new Function(code)()}catch(_){}})});var root=document.getElementById("gox-root");if(root){root.setAttribute("data-gox-state","static")}})();</script>`

func main() {
	projectDir := flag.String("project", "website", "GoVex project directory")
	outDir := flag.String("out", "dist/pages", "Output directory for static GitHub Pages files")
	basePath := flag.String("base", "/GoVex", "URL base path (e.g. /GoVex or empty for root)")
	govexBin := flag.String("govex", "", "Optional path to prebuilt govex binary")
	flag.Parse()

	if err := run(*projectDir, *outDir, *basePath, *govexBin); err != nil {
		fmt.Fprintf(os.Stderr, "export_pages: %v\n", err)
		os.Exit(1)
	}
}

func run(projectDir, outDir, basePath, govexBin string) error {
	base := normalizeBase(basePath)

	tmpDir, err := os.MkdirTemp("", "govex-pages-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmpDir)

	binPath := filepath.Join(tmpDir, "website-bin")
	if err := buildProject(projectDir, binPath, govexBin); err != nil {
		return err
	}

	cmd := exec.Command(binPath)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start website binary: %w", err)
	}
	defer func() {
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
			_, _ = cmd.Process.Wait()
		}
	}()

	const baseURL = "http://127.0.0.1:3000"
	if err := waitReady(baseURL + "/"); err != nil {
		return err
	}

	if err := os.RemoveAll(outDir); err != nil {
		return err
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(outDir, ".nojekyll"), nil, 0o644); err != nil {
		return err
	}

	routes := []struct {
		urlPath  string
		outFile  string
		wantCode int
	}{
		{urlPath: "/", outFile: "index.html", wantCode: http.StatusOK},
		{
			urlPath:  "/docs/getting-started",
			outFile:  filepath.Join("docs", "index.html"),
			wantCode: http.StatusOK,
		},
		{
			urlPath:  "/docs/getting-started",
			outFile:  filepath.Join("docs", "getting-started", "index.html"),
			wantCode: http.StatusOK,
		},
		{
			urlPath:  "/examples",
			outFile:  filepath.Join("examples", "index.html"),
			wantCode: http.StatusOK,
		},
		{urlPath: "/404", outFile: "404.html", wantCode: http.StatusNotFound},
	}

	client := &http.Client{
		Timeout: 10 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	for _, rt := range routes {
		resp, err := client.Get(baseURL + rt.urlPath)
		if err != nil {
			return fmt.Errorf("fetch %s: %w", rt.urlPath, err)
		}
		body, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if readErr != nil {
			return fmt.Errorf("read %s: %w", rt.urlPath, readErr)
		}
		if resp.StatusCode != rt.wantCode {
			return fmt.Errorf(
				"GET %s returned status %d, want %d",
				rt.urlPath,
				resp.StatusCode,
				rt.wantCode,
			)
		}

		html := rewriteForStaticPages(string(body), base)
		dest := filepath.Join(outDir, rt.outFile)
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(dest, []byte(html), 0o644); err != nil {
			return err
		}
		fmt.Printf("Exported %s -> %s\n", rt.urlPath, dest)
	}

	publicDir := filepath.Join(projectDir, "public")
	if info, err := os.Stat(publicDir); err == nil && info.IsDir() {
		if err := copyDir(publicDir, outDir); err != nil {
			return fmt.Errorf("copy public assets: %w", err)
		}
	}

	return nil
}

func buildProject(projectDir, binPath, govexBin string) error {
	var cmd *exec.Cmd
	if govexBin != "" {
		cmd = exec.Command(govexBin, "build", projectDir, "-o", binPath)
	} else {
		cmd = exec.Command("go", "run", "./cmd/govex", "build", projectDir, "-o", binPath)
	}
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func waitReady(url string) error {
	client := &http.Client{Timeout: time.Second}
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		resp, err := client.Get(url)
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return nil
			}
		}
		time.Sleep(150 * time.Millisecond)
	}
	return errors.New("timed out waiting for website binary on 127.0.0.1:3000")
}

func normalizeBase(raw string) string {
	b := strings.TrimSpace(raw)
	if b == "" || b == "/" {
		return ""
	}
	if !strings.HasPrefix(b, "/") {
		b = "/" + b
	}
	return strings.TrimRight(b, "/")
}

func rewriteForStaticPages(html, base string) string {
	clientTag := `<script src="/_gox/client.js"></script>`
	html = strings.ReplaceAll(html, clientTag, staticPagesShim)

	if base == "" {
		return html
	}

	for _, attr := range []string{`href="/`, `src="/`, `content="/`} {
		// Preserve protocol-relative URLs like href="//example.com".
		protoPlaceholder := strings.TrimSuffix(attr, `/`) + `__PROTO_REL__`
		html = strings.ReplaceAll(html, attr+`/`, protoPlaceholder)
		html = strings.ReplaceAll(html, attr, strings.TrimSuffix(attr, `/`)+base+`/`)
		html = strings.ReplaceAll(html, protoPlaceholder, attr+`/`)
	}
	return html
}

func copyDir(src, dst string) error {
	return filepath.WalkDir(src, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
}
