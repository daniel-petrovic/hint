package engine

import (
	"os"
	"path/filepath"
	"testing"

	"hint/src/metadata"
)

func loadStore(t *testing.T) *metadata.Store {
	t.Helper()
	dir := findDataDir(t)
	s, err := metadata.LoadDir(dir)
	if err != nil {
		t.Fatalf("load metadata: %v", err)
	}
	return s
}

func findDataDir(t *testing.T) string {
	t.Helper()
	wd, _ := os.Getwd()
	d := wd
	for i := 0; i < 6; i++ {
		p := filepath.Join(d, "data")
		if st, err := os.Stat(p); err == nil && st.IsDir() {
			return p
		}
		d = filepath.Dir(d)
	}
	t.Fatalf("could not find data dir from %s", wd)
	return ""
}

func TestParseCurlOption(t *testing.T) {
	p := ParseLine("curl -", 6)
	if p.Command != "curl" || p.Kind != ContextOption {
		t.Fatalf("got %+v", p)
	}
}

func TestParseCurlOptionValue(t *testing.T) {
	p := ParseLine("curl -X ", 8)
	if p.Kind != ContextOptionValue || p.OptionName != "-X" {
		t.Fatalf("got %+v", p)
	}
}

func TestCompleteCurlX(t *testing.T) {
	s := loadStore(t)
	r := Complete(s, "curl -X ", 8)
	if len(r.Suggestions) == 0 {
		t.Fatalf("no suggestions")
	}
	found := false
	for _, sg := range r.Suggestions {
		if sg.Value == "POST" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected POST in %+v", r.Suggestions)
	}
}

func TestCompleteTar(t *testing.T) {
	s := loadStore(t)
	r := Complete(s, "tar -", 5)
	if len(r.Suggestions) == 0 {
		t.Fatalf("no suggestions")
	}
}
