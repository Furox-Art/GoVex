package server

import (
	"bufio"
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	goxrt "github.com/newoxanamerym/GoVex/pkg/runtime"
)

type counterTestComp struct {
	ctx   *goxrt.Context
	count int
	label string
}

func (c *counterTestComp) Render(w io.Writer) error {
	c.ctx.RegisterBinder("label", func(v string) { c.label = v })
	c.ctx.RegisterHandler("inc", func(_ []any) { c.count++ })
	c.ctx.RegisterHandler("ask", func(_ []any) {
		res := goxrt.EvalJS[string](c.ctx, `window.prompt("Name?")`, nil)
		if res != "" {
			c.label = res
		}
	})
	_, err := fmt.Fprintf(w, `<div><span>%s:%d</span><button data-gox-on-click="inc">+1</button></div>`, c.label, c.count)
	return err
}

func TestSSRAndClientJS(t *testing.T) {
	app := New("Test", func(ctx *goxrt.Context) goxrt.Component {
		return &counterTestComp{ctx: ctx, count: 42, label: "GoX"}
	})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	app.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("GET / status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "<span>GoX:42</span>") || !strings.Contains(body, `/_gox/client.js`) {
		t.Fatalf("unexpected SSR HTML: %s", body)
	}

	reqJS := httptest.NewRequest(http.MethodGet, "/_gox/client.js", nil)
	recJS := httptest.NewRecorder()
	app.ServeHTTP(recJS, reqJS)
	if recJS.Code != http.StatusOK || !strings.Contains(recJS.Body.String(), "morphRoot") {
		t.Fatalf("unexpected /_gox/client.js response: status=%d", recJS.Code)
	}
}

func TestWebSocketLiveEventAndJSEval(t *testing.T) {
	app := New("Test", func(ctx *goxrt.Context) goxrt.Component {
		return &counterTestComp{ctx: ctx, count: 1, label: "Init"}
	})

	ts := httptest.NewServer(app)
	defer ts.Close()

	// Perform raw RFC 6455 client handshake
	conn, err := net.Dial("tcp", strings.TrimPrefix(ts.URL, "http://"))
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer conn.Close()

	keyBytes := make([]byte, 16)
	_, _ = rand.Read(keyBytes)
	wsKey := base64.StdEncoding.EncodeToString(keyBytes)

	fmt.Fprintf(conn, "GET /_gox/ws HTTP/1.1\r\nHost: localhost\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Key: %s\r\nSec-WebSocket-Version: 13\r\n\r\n", wsKey)

	br := bufio.NewReader(conn)
	statusLine, err := br.ReadString('\n')
	if err != nil || !strings.Contains(statusLine, "101") {
		t.Fatalf("expected 101 Switching Protocols, got %q (err=%v)", statusLine, err)
	}
	for {
		line, err := br.ReadString('\n')
		if err != nil {
			t.Fatalf("read header: %v", err)
		}
		if line == "\r\n" {
			break
		}
	}

	readServerMsg := func() serverMessage {
		t.Helper()
		hdr := make([]byte, 2)
		if _, err := io.ReadFull(br, hdr); err != nil {
			t.Fatalf("read ws header: %v", err)
		}
		n := uint64(hdr[1] & 0x7F)
		if n == 126 {
			ext := make([]byte, 2)
			_, _ = io.ReadFull(br, ext)
			n = uint64(binary.BigEndian.Uint16(ext))
		}
		payload := make([]byte, n)
		if _, err := io.ReadFull(br, payload); err != nil {
			t.Fatalf("read ws payload: %v", err)
		}
		var msg serverMessage
		if err := json.Unmarshal(payload, &msg); err != nil {
			t.Fatalf("unmarshal server msg: %v", err)
		}
		return msg
	}

	sendClientMsg := func(msg clientMessage) {
		t.Helper()
		data, _ := json.Marshal(msg)
		mask := [4]byte{1, 2, 3, 4}
		var frame []byte
		frame = append(frame, 0x81) // FIN + text
		if len(data) < 126 {
			frame = append(frame, 0x80|byte(len(data)))
		} else {
			frame = append(frame, 0x80|126, byte(len(data)>>8), byte(len(data)))
		}
		frame = append(frame, mask[:]...)
		for i, b := range data {
			frame = append(frame, b^mask[i%4])
		}
		if _, err := conn.Write(frame); err != nil {
			t.Fatalf("write ws frame: %v", err)
		}
	}

	// 1. Initial patch
	msg := readServerMsg()
	if msg.Type != "patch" || !strings.Contains(msg.HTML, "Init:1") {
		t.Fatalf("unexpected initial patch: %+v", msg)
	}

	// 2. Dispatch `inc` event with bound `label`
	sendClientMsg(clientMessage{
		Type:  "event",
		ID:    "inc",
		Binds: map[string]string{"label": "Live"},
	})
	msg = readServerMsg()
	if msg.Type != "patch" || !strings.Contains(msg.HTML, "Live:2") {
		t.Fatalf("expected updated patch Live:2, got %+v", msg)
	}

	// 3. Dispatch `ask` event -> server sends js_eval -> client sends js_result -> server sends updated patch!
	sendClientMsg(clientMessage{Type: "event", ID: "ask"})
	evalMsg := readServerMsg()
	if evalMsg.Type != "js_eval" || evalMsg.ID == "" {
		t.Fatalf("expected js_eval from server, got %+v", evalMsg)
	}
	sendClientMsg(clientMessage{Type: "js_result", ID: evalMsg.ID, Value: "VexMaster"})
	patchMsg := readServerMsg()
	if patchMsg.Type != "patch" || !strings.Contains(patchMsg.HTML, "VexMaster:2") {
		t.Fatalf("expected patch VexMaster:2 after @js return, got %+v", patchMsg)
	}
}
