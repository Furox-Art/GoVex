package desktop

import (
	"context"
	"errors"
	"net"
	"net/http"
	"time"
)

// Options configures a standalone GoVex desktop window.
type Options struct {
	Title  string
	Width  int
	Height int
}

// Run serves handler on an ephemeral loopback port (127.0.0.1:0), opens a native
// desktop window pointed at it, and shuts down the HTTP server when the window closes.
func Run(handler http.Handler, opts Options) error {
	if opts.Title == "" {
		opts.Title = "GoVex App"
	}
	if opts.Width <= 0 {
		opts.Width = 1200
	}
	if opts.Height <= 0 {
		opts.Height = 800
	}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	defer ln.Close()

	srv := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	srvErrCh := make(chan error, 1)
	go func() {
		err := srv.Serve(ln)
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			srvErrCh <- err
			return
		}
		srvErrCh <- nil
	}()

	winErr := openWindow("http://"+ln.Addr().String(), opts)

	shutCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutCtx)

	if winErr != nil {
		return winErr
	}
	return <-srvErrCh
}
