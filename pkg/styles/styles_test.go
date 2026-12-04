package styles

import (
	"strings"
	"testing"
)

func TestStyleCSSAndMerge(t *testing.T) {
	base := Style{
		Bg:      Colors.White,
		Padding: EdgeAll(Px(16)),
		Radius:  Px(12),
		Border:  Border(1, Colors.Gray200),
	}

	got := base.CSS()
	for _, want := range []string{"background:#ffffff;", "padding:16px;", "border-radius:12px;", "border:1px solid #e5e7eb;"} {
		if !strings.Contains(got, want) {
			t.Errorf("CSS() = %q, missing %q", got, want)
		}
	}

	danger := base.Merge(Style{Bg: Colors.Red600, Color: Colors.White})
	if !strings.Contains(danger.CSS(), "background:#dc2626;") || !strings.Contains(danger.CSS(), "padding:16px;") {
		t.Errorf("Merge() = %q, unexpected output", danger.CSS())
	}
}
