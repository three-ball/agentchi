package config

import (
	"path/filepath"
	"testing"
)

func TestRoundTrip(t *testing.T) {
	p := filepath.Join(t.TempDir(), "sub", "window.json")
	if _, ok := Load(p); ok {
		t.Fatal("missing file should not load")
	}
	want := Anchor{Right: 1900, Bottom: 1000}
	if err := Save(p, want); err != nil {
		t.Fatal(err)
	}
	got, ok := Load(p)
	if !ok || got != want {
		t.Fatalf("got %+v ok=%v, want %+v", got, ok, want)
	}
}
