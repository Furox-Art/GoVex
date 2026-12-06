package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
)

// DevOptions configures `govex dev`.
type DevOptions struct {
	ProjectDir   string
	Port         int
	InternalPort int
}

// RunDev starts the GoVex development workflow:
//   - Reverse-proxy on :Port holding requests cleanly during binary swaps
//   - Incremental Vex + Go rebuild on .gox/.go/.css file changes
//   - Automatic restart of `.gox/dev-server`
func RunDev(opts DevOptions) error {
	if opts.Port == 0 {
		opts.Port = 3000
	}
	if opts.InternalPort == 0 {
		opts.InternalPort = opts.Port + 1
	}

	builder, err := NewBuilder(opts.ProjectDir)
	if err != nil {
		return err
	}

	devBinName := "dev-server"
	if runtime.GOOS == "windows" {
		devBinName += ".exe"
	}
	binPath := filepath.Join(builder.ProjectDir, ".gox", devBinName)
	internalAddr := fmt.Sprintf("127.0.0.1:%d", opts.InternalPort)
	targetURL, _ := url.Parse("http://" + internalAddr)

	runner := &devRunner{
		builder:      builder,
		binPath:      binPath,
		internalAddr: internalAddr,
		readyCh:      make(chan struct{}),
	}

	// Initial build & start
	PrintDevBanner(opts.Port, builder.ProjectDir)
	if err := runner.rebuildAndSwap(); err != nil {
		stage := classifyErrorStage(err)
		runner.setError(stage, err.Error())
		PrintBuildError(stage, err)
	}

	// Start reverse-proxy (with /_gox/dev-status + live browser Error Overlay)
	rp := httputil.NewSingleHostReverseProxy(targetURL)
	proxyHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/_gox/dev-status" {
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Cache-Control", "no-store")
			stage, errMsg := runner.getError()
			_ = json.NewEncoder(w).Encode(map[string]any{
				"ok":    errMsg == "",
				"stage": stage,
				"error": errMsg,
			})
			return
		}

		if stage, errMsg := runner.getError(); errMsg != "" {
			if r.URL.Path == "/_gox/ws" {
				http.Error(w, errMsg, http.StatusServiceUnavailable)
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(RenderErrorOverlayHTML(stage, errMsg)))
			return
		}

		if err := runner.waitReady(r.Context()); err != nil {
			if stage, errMsg := runner.getError(); errMsg != "" {
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(RenderErrorOverlayHTML(stage, errMsg)))
				return
			}
			http.Error(w, "GoVex dev server is rebuilding...", http.StatusServiceUnavailable)
			return
		}
		rp.ServeHTTP(w, r)
	})

	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", opts.Port),
		Handler: proxyHandler,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("dev proxy error: %v", err)
		}
	}()

	// File watcher loop (150ms poll — zero external deps, works everywhere)
	go watchLoop(ctx, builder.ProjectDir, 150*time.Millisecond, func(changed []string) {
		fmt.Printf("  %s %s\n", Yellow("↻ Changed:"), Bold(strings.Join(changed, ", ")))
		if err := runner.rebuildAndSwap(); err != nil {
			stage := classifyErrorStage(err)
			runner.setError(stage, err.Error())
			PrintBuildError(stage, err)
		}
	})

	<-ctx.Done()
	fmt.Printf("\n  %s\n", Dim("Shutting down GoVex dev..."))
	runner.stopChild()
	shutCtx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutCtx); err != nil {
		_ = srv.Close()
	}
	return nil
}

type devRunner struct {
	builder      *Builder
	binPath      string
	internalAddr string

	mu           sync.Mutex
	cmd          *exec.Cmd
	ready        bool
	readyCh      chan struct{}
	lastErrStage string
	lastErrMsg   string
}

func (r *devRunner) setError(stage, msg string) {
	// Stop the old child process so connected browser tabs immediately see the error overlay
	r.stopChild()
	r.mu.Lock()
	r.lastErrStage = stage
	r.lastErrMsg = msg
	if !r.ready {
		r.ready = true
		close(r.readyCh)
	}
	r.mu.Unlock()
}

func (r *devRunner) getError() (string, string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.lastErrStage, r.lastErrMsg
}

func (r *devRunner) setRebuilding() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.lastErrStage = ""
	r.lastErrMsg = ""
	if r.ready {
		r.ready = false
		r.readyCh = make(chan struct{})
	}
}

func (r *devRunner) setReady() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.ready {
		r.ready = true
		close(r.readyCh)
	}
}

func (r *devRunner) waitReady(ctx context.Context) error {
	r.mu.Lock()
	if r.ready {
		r.mu.Unlock()
		return nil
	}
	ch := r.readyCh
	r.mu.Unlock()

	select {
	case <-ch:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(10 * time.Second):
		return fmt.Errorf("timeout waiting for dev server")
	}
}

func (r *devRunner) stopChild() {
	r.mu.Lock()
	cmd := r.cmd
	r.cmd = nil
	r.mu.Unlock()

	if cmd != nil && cmd.Process != nil {
		if runtime.GOOS == "windows" {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
			return
		}
		_ = cmd.Process.Signal(syscall.SIGTERM)
		done := make(chan struct{})
		go func() {
			_ = cmd.Wait()
			close(done)
		}()
		select {
		case <-done:
		case <-time.After(1 * time.Second):
			_ = cmd.Process.Kill()
		}
	}
}

func (r *devRunner) rebuildAndSwap() error {
	r.setRebuilding()

	// Build to a temp path first, then swap atomically
	tmpBin := r.binPath + ".next"
	if runtime.GOOS == "windows" {
		tmpBin = strings.TrimSuffix(r.binPath, ".exe") + ".next.exe"
	}
	stats, err := r.builder.Build(tmpBin, true)
	if err != nil {
		return err
	}

	r.stopChild()
	if runtime.GOOS == "windows" {
		_ = os.Remove(r.binPath)
	}
	if err := os.Rename(tmpBin, r.binPath); err != nil {
		return err
	}

	cmd := exec.Command(r.binPath)
	cmd.Dir = r.builder.ProjectDir
	cmd.Env = append(os.Environ(), "GOX_ADDR="+r.internalAddr, "GOX_DEV=1")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start dev-server: %w", err)
	}

	r.mu.Lock()
	r.cmd = cmd
	r.mu.Unlock()

	// Wait until the internal TCP port accepts connections
	if err := waitForPort(r.internalAddr, 3*time.Second); err != nil {
		return err
	}

	r.setReady()
	fmt.Printf("  %s %s\n",
		BoldGreen("✓ Ready"),
		Dim(fmt.Sprintf("(Vex: %d compiled / %d cached in %dms, Go: %dms)",
			stats.GoxCompiled, stats.GoxSkipped, stats.VexTime.Milliseconds(), stats.GoBuildTime.Milliseconds())))
	return nil
}

func classifyErrorStage(err error) string {
	s := err.Error()
	switch {
	case strings.Contains(s, "vex parse"):
		return "Vex Parse Error"
	case strings.Contains(s, "vex compile"), strings.Contains(s, "vex format"):
		return "Vex Compile Error"
	case strings.Contains(s, "go build"):
		return "Go Build Error"
	default:
		return "Build Error"
	}
}

func waitForPort(addr string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		conn, err := net.DialTimeout("tcp", addr, 100*time.Millisecond)
		if err == nil {
			_ = conn.Close()
			return nil
		}
		time.Sleep(25 * time.Millisecond)
	}
	return fmt.Errorf("dev-server did not listen on %s within %s", addr, timeout)
}

func watchLoop(ctx context.Context, root string, interval time.Duration, onChange func(changed []string)) {
	snapshot := scanModTimes(root)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			next := scanModTimes(root)
			var changed []string
			for path, mt := range next {
				if prev, ok := snapshot[path]; !ok || !mt.Equal(prev) {
					rel, _ := filepath.Rel(root, path)
					changed = append(changed, rel)
				}
			}
			for path := range snapshot {
				if _, ok := next[path]; !ok {
					rel, _ := filepath.Rel(root, path)
					changed = append(changed, rel+" (deleted)")
				}
			}
			if len(changed) > 0 {
				snapshot = next
				onChange(changed)
			}
		}
	}
}

func scanModTimes(root string) map[string]time.Time {
	m := make(map[string]time.Time)
	_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			name := d.Name()
			if name == ".git" || name == ".gox" || name == "node_modules" || name == "dist" || name == "gen" {
				return filepath.SkipDir
			}
			return nil
		}
		ext := filepath.Ext(d.Name())
		if ext == ".gox" || ext == ".go" || ext == ".css" {
			if info, err := d.Info(); err == nil {
				m[path] = info.ModTime()
			}
		}
		return nil
	})
	return m
}
