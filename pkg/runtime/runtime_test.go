package runtime

import (
	"io"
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

func (m mockBridge) ExecJS(code string, vars map[string]any)          {}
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
