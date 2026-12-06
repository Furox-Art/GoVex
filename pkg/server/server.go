package server

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	goxrt "github.com/newoxanamerym/GoVex/pkg/runtime"
)

//go:embed client.js
var clientJS []byte

// ComponentFactory creates a fresh component instance bound to a runtime Context.
type ComponentFactory func(ctx *goxrt.Context) goxrt.Component

// App serves a GoX application over HTTP (SSR) + WebSocket (live updates & @js bridge).
type App struct {
	Title       string
	Styles      string
	Factory     ComponentFactory
	DevMode     bool
	CheckOrigin func(r *http.Request) bool // Optional WebSocket Origin validator (defaults to strict same-origin)
	mux         *http.ServeMux
}

// New creates a new GoX HTTP/WebSocket server for the given root component factory.
func New(title string, factory ComponentFactory) *App {
	app := &App{
		Title:   title,
		Factory: factory,
		DevMode: os.Getenv("GOX_DEV") == "1",
		mux:     http.NewServeMux(),
	}
	app.mux.HandleFunc("/", app.handleIndex)
	app.mux.HandleFunc("/_gox/client.js", app.handleClientJS)
	app.mux.HandleFunc("/_gox/ws", app.handleWS)
	return app
}

func (a *App) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	a.mux.ServeHTTP(w, r)
}

// ListenAndServe starts the GoX HTTP/WebSocket server.
// If GOX_ADDR is set (e.g. by `gox dev`), it overrides addr.
func (a *App) ListenAndServe(addr string) error {
	if envAddr := os.Getenv("GOX_ADDR"); envAddr != "" {
		addr = envAddr
	}
	display := addr
	if strings.HasPrefix(addr, ":") {
		display = "localhost" + addr
	}
	log.Printf("GoVex server listening on http://%s", display)
	return http.ListenAndServe(addr, a)
}

func (a *App) handleClientJS(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	_, _ = w.Write(clientJS)
}

func (a *App) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	ctx := goxrt.NewContext()
	ctx.ReqCtx = r.Context()
	comp := a.Factory(ctx)

	ctx.BeginRender()
	var body bytes.Buffer
	err := comp.Render(&body)
	ctx.EndRender()
	if err != nil {
		http.Error(w, "render error: "+err.Error(), http.StatusInternalServerError)
		return
	}
	dynCSS := ctx.CollectedCSS()

	css := a.Styles
	if styled, ok := comp.(goxrt.StyledComponent); ok {
		if compCSS := styled.Styles(); compCSS != "" {
			if css != "" {
				css += "\n"
			}
			css += compCSS
		}
	}

	rootAttr := ""
	if a.DevMode {
		rootAttr = ` data-gox-dev="1"`
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w, `<!DOCTYPE html>
<html lang="fr">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>%s</title>
  <style>%s</style>
  <style id="gox-dynamic-styles">%s</style>
</head>
<body>
  <div id="gox-root"%s>%s</div>
  <script src="/_gox/client.js"></script>
</body>
</html>`, a.Title, css, dynCSS, rootAttr, body.String())
}

// Wire protocol messages
type clientMessage struct {
	Type  string            `json:"type"`
	ID    string            `json:"id"`
	Binds map[string]string `json:"binds"`
	Value any               `json:"value"`
	Error string            `json:"error"`
}

type serverMessage struct {
	Type   string         `json:"type"`
	ID     string         `json:"id,omitempty"`
	Target string         `json:"target,omitempty"`
	HTML   string         `json:"html,omitempty"`
	CSS    *string        `json:"css,omitempty"`
	Code   string         `json:"code,omitempty"`
	Vars   map[string]any `json:"vars,omitempty"`
}

type jsEvalResult struct {
	val any
	err error
}

// wsSession manages one live browser tab's WebSocket connection, component instance, and @js bridge.
type wsSession struct {
	ws        *wsConn
	ctx       context.Context
	cancel    context.CancelFunc
	rtCtx     *goxrt.Context
	comp      goxrt.Component
	events    chan clientMessage
	renderMu  sync.Mutex
	lastHTML  string
	lastCSS   string
	evalSeq   atomic.Uint64
	pendingMu sync.Mutex
	pending   map[string]chan jsEvalResult
}

const (
	wsPingInterval   = 25 * time.Second
	wsReadTimeout    = 60 * time.Second
	wsEventQueueSize = 64
)

func (a *App) handleWS(w http.ResponseWriter, r *http.Request) {
	check := a.CheckOrigin
	if check == nil {
		check = checkSameOrigin
	}
	if !check(r) {
		http.Error(w, "websocket origin not allowed", http.StatusForbidden)
		return
	}

	ws, err := upgradeWebSocket(w, r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithCancel(r.Context())
	sess := &wsSession{
		ws:      ws,
		ctx:     ctx,
		cancel:  cancel,
		rtCtx:   goxrt.NewContext(),
		events:  make(chan clientMessage, wsEventQueueSize),
		pending: make(map[string]chan jsEvalResult),
	}
	sess.rtCtx.ReqCtx = ctx
	sess.rtCtx.Bridge = sess
	sess.comp = a.Factory(sess.rtCtx)
	sess.rtCtx.OnDirty = func() {
		sess.pushPatch()
	}

	defer func() {
		cancel()
		_ = ws.Close()
		sess.failAllPending(errors.New("websocket disconnected"))
	}()

	// Dedicated per-session event worker serializes state mutations without blocking the WS read loop for @js[T](...)
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case ev := <-sess.events:
				sess.handleEvent(ev)
			}
		}
	}()

	// Heartbeat goroutine: pings client periodically so dead tabs are reaped cleanly
	go func() {
		ticker := time.NewTicker(wsPingInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if err := ws.WritePing(); err != nil {
					cancel()
					_ = ws.Close()
					return
				}
			}
		}
	}()

	if r.URL.Query().Get("recover") == "1" {
		// Prime binders/handlers without pushing an initial patch that would overwrite half-filled DOM inputs
		sess.primeRender()
	} else {
		// Initial render to bind server-side handlers on this live session
		sess.pushPatch()
	}

	for {
		_ = ws.SetReadDeadline(time.Now().Add(wsReadTimeout))
		raw, err := ws.ReadText()
		if err != nil {
			return
		}

		var msg clientMessage
		if err := json.Unmarshal(raw, &msg); err != nil {
			continue
		}

		switch msg.Type {
		case "event", "recover":
			select {
			case sess.events <- msg:
			default:
				// Backpressure: drop excess events when the per-session queue is full
			}

		case "js_result":
			sess.resolvePending(msg.ID, msg.Value, msg.Error)
		}
	}
}

func (s *wsSession) handleEvent(msg clientMessage) {
	s.renderMu.Lock()
	for k, v := range msg.Binds {
		s.rtCtx.SetBind(k, v)
	}
	s.renderMu.Unlock()

	if msg.Type == "recover" {
		s.pushPatch()
		return
	}
	s.rtCtx.Dispatch(msg.ID, nil)
}

func (s *wsSession) primeRender() {
	s.renderMu.Lock()
	defer s.renderMu.Unlock()

	s.rtCtx.BeginRender()
	err := s.comp.Render(io.Discard)
	s.rtCtx.EndRender()
	if err != nil {
		log.Printf("gox render error: %v", err)
	}
}

func (s *wsSession) pushPatch() {
	s.renderMu.Lock()
	defer s.renderMu.Unlock()

	s.rtCtx.BeginRender()
	var buf bytes.Buffer
	err := s.comp.Render(&buf)
	s.rtCtx.EndRender()
	if err != nil {
		log.Printf("gox render error: %v", err)
		return
	}

	nextHTML := buf.String()
	nextCSS := s.rtCtx.CollectedCSS()
	if nextHTML == s.lastHTML && nextCSS == s.lastCSS {
		return
	}
	s.lastHTML = nextHTML

	msg := serverMessage{
		Type: "patch",
		HTML: nextHTML,
	}
	if nextCSS != s.lastCSS {
		s.lastCSS = nextCSS
		msg.CSS = &nextCSS
	}

	s.sendJSON(msg)
}

func (s *wsSession) sendJSON(msg serverMessage) {
	data, err := json.Marshal(msg)
	if err != nil {
		return
	}
	if err := s.ws.WriteText(data); err != nil {
		s.cancel()
		_ = s.ws.Close()
	}
}

// ExecJS implements goxrt.JSBridge (fire-and-forget @js(...)).
func (s *wsSession) ExecJS(code string, vars map[string]any) {
	s.sendJSON(serverMessage{
		Type: "js_exec",
		Code: code,
		Vars: vars,
	})
}

// EvalJS implements goxrt.JSBridge (synchronous @js[T](...) waiting for browser reply).
func (s *wsSession) EvalJS(code string, vars map[string]any) (any, error) {
	id := fmt.Sprintf("js_%d", s.evalSeq.Add(1))
	ch := make(chan jsEvalResult, 1)

	s.pendingMu.Lock()
	s.pending[id] = ch
	s.pendingMu.Unlock()

	defer func() {
		s.pendingMu.Lock()
		delete(s.pending, id)
		s.pendingMu.Unlock()
	}()

	s.sendJSON(serverMessage{
		Type: "js_eval",
		ID:   id,
		Code: code,
		Vars: vars,
	})

	timer := time.NewTimer(60 * time.Second)
	defer timer.Stop()

	select {
	case res := <-ch:
		return res.val, res.err
	case <-s.ctx.Done():
		return nil, s.ctx.Err()
	case <-timer.C:
		return nil, errors.New("gox: @js eval timed out")
	}
}

func (s *wsSession) resolvePending(id string, val any, errMsg string) {
	s.pendingMu.Lock()
	ch, ok := s.pending[id]
	s.pendingMu.Unlock()
	if !ok {
		return
	}
	var err error
	if errMsg != "" {
		err = errors.New(errMsg)
	}
	ch <- jsEvalResult{val: val, err: err}
}

func (s *wsSession) failAllPending(err error) {
	s.pendingMu.Lock()
	defer s.pendingMu.Unlock()
	for id, ch := range s.pending {
		select {
		case ch <- jsEvalResult{err: err}:
		default:
		}
		delete(s.pending, id)
	}
}
