package modfile

import (
	"path/filepath"
	"testing"
)

func TestParseAndResolve(t *testing.T) {
	src := `
// _mod.gox
map {
    root       -> "./src/App.gox"
    ui         -> "./src/components/ui/"
    services   -> "./src/services/"
    styles     -> "./src/styles/"
}
`
	mf, err := Parse(src)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	mf.RootDir = "/project"

	if len(mf.Aliases) != 4 {
		t.Fatalf("expected 4 aliases, got %d", len(mf.Aliases))
	}

	tests := []struct {
		in   string
		want string
	}{
		{"root", filepath.Join("/project", "src/App.gox")},
		{"ui", filepath.Join("/project", "src/components/ui")},
		{"ui/forms", filepath.Join("/project", "src/components/ui/forms")},
		{"services", filepath.Join("/project", "src/services")},
		{"./local/foo.gox", filepath.Join("/project", "local/foo.gox")},
	}

	for _, tc := range tests {
		got, err := mf.Resolve(tc.in)
		if err != nil {
			t.Errorf("Resolve(%q) unexpected error: %v", tc.in, err)
			continue
		}
		if got != tc.want {
			t.Errorf("Resolve(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}

	if _, err := mf.Resolve("unknown/pkg"); err == nil {
		t.Errorf("expected error for unknown alias")
	}
}

func TestParseErrors(t *testing.T) {
	cases := []string{
		`invalid { a -> "./a" }`,
		`map { a "./a" }`,
		`map { a -> "./a"`,
		`map { a -> "./a" a -> "./b" }`,
	}
	for _, src := range cases {
		if _, err := Parse(src); err == nil {
			t.Errorf("expected parse error for %q, got nil", src)
		}
	}
}
