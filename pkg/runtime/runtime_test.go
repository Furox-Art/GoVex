package runtime

import (
	"bytes"
	"io"
	"strings"
	"testing"
)

type stubComp struct {
	id int
}

func (s *stubComp) Render(w io.Writer) error { return nil }

func TestChildReconciliationAndPruning(t *testing.T) {
	ctx := NewContext()
	created := 0

	factory := func() Component {
		created++
		return &stubComp{id: created}
	}

	// Render 1: mounts child A and child B
	ctx.BeginRender()
	a1 := ctx.MountChild("Badge:1", PropsSig("En cours", false), factory)
	b1 := ctx.MountChild("Badge:2", PropsSig("Terminée", true), factory)
	ctx.EndRender()

	if created != 2 || ctx.ChildCount() != 2 {
		t.Fatalf("after render 1: created=%d count=%d, want 2/2", created, ctx.ChildCount())
	}

	// Render 2: same props for A -> reused; changed props for B -> recreated
	ctx.BeginRender()
	a2 := ctx.MountChild("Badge:1", PropsSig("En cours", false), factory)
	b2 := ctx.MountChild("Badge:2", PropsSig("En cours", false), factory)
	ctx.EndRender()

	if a1 != a2 {
		t.Errorf("expected child A to be reused when props unchanged")
	}
	if b1 == b2 {
		t.Errorf("expected child B to be recreated when props changed")
	}
	if created != 3 || ctx.ChildCount() != 2 {
		t.Fatalf("after render 2: created=%d count=%d, want 3/2", created, ctx.ChildCount())
	}

	// Render 3: only A rendered -> B is pruned automatically from RAM
	ctx.BeginRender()
	_ = ctx.MountChild("Badge:1", PropsSig("En cours", false), factory)
	ctx.EndRender()

	if ctx.ChildCount() != 1 {
		t.Fatalf("after render 3: count=%d, want 1 (child B should be pruned)", ctx.ChildCount())
	}
}

type mockBridge struct {
	val any
}

func (m mockBridge) ExecJS(code string, vars map[string]any)              {}
func (m mockBridge) EvalJS(code string, vars map[string]any) (any, error) { return m.val, nil }

func TestEvalJSSafeTypeCoercion(t *testing.T) {
	ctx := NewContext()
	ctx.Bridge = mockBridge{val: float64(42)}

	if got := EvalJS[int](ctx, "1+41", nil); got != 42 {
		t.Errorf("EvalJS[int] from float64 = %d, want 42", got)
	}
	// Wrong type must safely return zero value without panicking
	if got := EvalJS[string](ctx, "42", nil); got != "" {
		t.Errorf("EvalJS[string] from float64 = %q, want empty string", got)
	}
}

type mockRuleStyle struct {
	hasRules bool
	cls      string
	css      string
	inline   string
}

func (m mockRuleStyle) HasRules() bool                 { return m.hasRules }
func (m mockRuleStyle) CompileClass() (string, string) { return m.cls, m.css }
func (m mockRuleStyle) String() string                 { return m.inline }

func TestWriteClassAndStyleResponsiveAndPlain(t *testing.T) {
	ctx := NewContext()
	ctx.BeginRender()

	var respBuf bytes.Buffer
	rs := mockRuleStyle{
		hasRules: true,
		cls:      "gx-1234abcd",
		css:      ".gx-1234abcd{padding:12px;}\n@media (min-width: 768px){.gx-1234abcd{padding:24px;}}\n",
		inline:   "padding:12px;",
	}
	if err := WriteClassAndStyle(&respBuf, ctx, "card", rs); err != nil {
		t.Fatalf("WriteClassAndStyle responsive failed: %v", err)
	}
	gotResp := respBuf.String()
	if gotResp != ` class="card gx-1234abcd"` {
		t.Errorf("got %q, want ` class=\"card gx-1234abcd\"`", gotResp)
	}
	if !strings.Contains(ctx.CollectedCSS(), "@media (min-width: 768px)") {
		t.Errorf("expected CollectedCSS() to contain media rule, got %q", ctx.CollectedCSS())
	}

	var plainBuf bytes.Buffer
	plain := mockRuleStyle{
		hasRules: false,
		inline:   "color:#111827;",
	}
	if err := WriteClassAndStyle(&plainBuf, ctx, "badge", plain); err != nil {
		t.Fatalf("WriteClassAndStyle plain failed: %v", err)
	}
	if got := plainBuf.String(); got != ` class="badge" style="color:#111827;"` {
		t.Errorf("plain got %q", got)
	}

	var nilPtr *mockRuleStyle
	var nilBuf bytes.Buffer
	if err := WriteClassAndStyle(&nilBuf, ctx, "empty", nilPtr); err != nil {
		t.Fatalf("WriteClassAndStyle nil ptr failed: %v", err)
	}
	if got := nilBuf.String(); got != ` class="empty"` {
		t.Errorf("nil ptr got %q", got)
	}

	// Next render pass resets CollectedCSS
	ctx.BeginRender()
	if ctx.CollectedCSS() != "" {
		t.Errorf("expected empty CollectedCSS after BeginRender, got %q", ctx.CollectedCSS())
	}
}

func TestHandlerPruningOnBeginRender(t *testing.T) {
	ctx := NewContext()
	boundVal := ""
	ctx.RegisterBinder("input", func(v string) { boundVal = v })

	// Render 1 registers 3 handlers
	ctx.BeginRender()
	ctx.RegisterHandler("evt_1", func(_ []any) {})
	ctx.RegisterHandler("evt_2", func(_ []any) {})
	ctx.RegisterHandler("evt_3", func(_ []any) {})
	ctx.EndRender()

	if ctx.HandlerCount() != 3 {
		t.Fatalf("after render 1: HandlerCount = %d, want 3", ctx.HandlerCount())
	}

	// Render 2 registers only evt_1 -> evt_2 and evt_3 must be pruned
	ctx.BeginRender()
	ctx.RegisterHandler("evt_1", func(_ []any) {})
	ctx.EndRender()

	if ctx.HandlerCount() != 1 {
		t.Fatalf("after render 2: HandlerCount = %d, want 1", ctx.HandlerCount())
	}
	if ctx.Dispatch("evt_2", nil) {
		t.Errorf("expected pruned handler evt_2 to return false on Dispatch")
	}
	if !ctx.Dispatch("evt_1", nil) {
		t.Errorf("expected active handler evt_1 to return true on Dispatch")
	}
	if !ctx.SetBind("input", "hello") || boundVal != "hello" {
		t.Errorf("expected binder to persist across BeginRender, got boundVal=%q", boundVal)
	}
}
