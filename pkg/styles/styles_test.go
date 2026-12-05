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

func TestResponsiveStyleCompileClass(t *testing.T) {
	plain := Style{Bg: Colors.White, Padding: Px(12)}
	if plain.HasRules() {
		t.Fatalf("expected plain style HasRules() = false")
	}
	if cls, css := plain.CompileClass(); cls != "" || css != "" {
		t.Fatalf("expected plain CompileClass() empty, got cls=%q css=%q", cls, css)
	}

	responsive := Style{
		Padding: Px(12),
		Color:   Colors.Gray900,
		Hover:   &Style{Bg: Colors.Gray100},
		Focus:   &Style{Border: Border(2, Colors.Blue500)},
		Dark:    &Style{Bg: Colors.Gray900, Color: Colors.White},
		Md:      &Style{Padding: Px(24), GridCols: "repeat(2, 1fr)"},
		Lg:      &Style{GridCols: "repeat(3, 1fr)"},
		Container: map[string]*Style{
			"480px": {FlexDirection: "row"},
		},
	}

	if !responsive.HasRules() {
		t.Fatalf("expected responsive style HasRules() = true")
	}

	cls1, css1 := responsive.CompileClass()
	cls2, css2 := responsive.CompileClass()
	if !strings.HasPrefix(cls1, "gx-") || len(cls1) != 11 {
		t.Fatalf("unexpected class name %q", cls1)
	}
	if cls1 != cls2 || css1 != css2 {
		t.Fatalf("CompileClass() is not deterministic")
	}

	for _, want := range []string{
		"." + cls1 + "{",
		"padding:12px;",
		"." + cls1 + ":hover{background:#f3f4f6;}",
		"." + cls1 + ":focus{border:2px solid #3b82f6;}",
		"body.dark ." + cls1 + "{background:#111827;color:#ffffff;}",
		"@media (min-width: 768px){." + cls1 + "{grid-template-columns:repeat(2, 1fr);padding:24px;}}",
		"@media (min-width: 1024px){." + cls1 + "{grid-template-columns:repeat(3, 1fr);}}",
		"@container (min-width: 480px){." + cls1 + "{flex-direction:row;}}",
	} {
		if !strings.Contains(css1, want) {
			t.Errorf("compiled CSS missing %q\nGot:\n%s", want, css1)
		}
	}

	merged := responsive.Merge(Style{
		Md: &Style{Padding: Px(32)},
	})
	_, mergedCSS := merged.CompileClass()
	if !strings.Contains(mergedCSS, "padding:32px;") || !strings.Contains(mergedCSS, "grid-template-columns:repeat(2, 1fr);") {
		t.Errorf("Merge() did not preserve/override Md sub-style:\n%s", mergedCSS)
	}

	if got := Fluid("1rem", "2.5vw", "2rem"); got != "clamp(1rem, 2.5vw, 2rem)" {
		t.Errorf("Fluid() = %q", got)
	}
	ag := AutoGrid("240px", Px(16))
	if !strings.Contains(ag.CSS(), "grid-template-columns:repeat(auto-fit, minmax(240px, 1fr));") {
		t.Errorf("AutoGrid().CSS() = %q", ag.CSS())
	}
	stk := Stack(Px(16))
	if _, sc := stk.CompileClass(); !strings.Contains(sc, "@media (min-width: 768px)") || !strings.Contains(sc, "flex-direction:row;") {
		t.Errorf("Stack().CompileClass() = %q", sc)
	}
	cb := ContainerBox("card")
	if !strings.Contains(cb.CSS(), "container-type:inline-size;") || !strings.Contains(cb.CSS(), "container-name:card;") {
		t.Errorf("ContainerBox().CSS() = %q", cb.CSS())
	}
}
