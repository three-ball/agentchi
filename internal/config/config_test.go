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

func TestHosts(t *testing.T) {
	p := filepath.Join(t.TempDir(), "hosts.json")
	if h, err := LoadHosts(p); err != nil || len(h) != 0 {
		t.Fatalf("missing file: %v %v", h, err)
	}
	hs, added := AddHost(nil, "me@box")
	if !added {
		t.Fatal("not added")
	}
	if _, again := AddHost(hs, "me@box"); again {
		t.Fatal("duplicate added")
	}
	if err := SaveHosts(p, hs); err != nil {
		t.Fatal(err)
	}
	got, err := LoadHosts(p)
	if err != nil || len(got) != 1 || got[0].SSH != "me@box" || got[0].Port(47821) != 47821 {
		t.Fatalf("got %+v %v", got, err)
	}
	if left, ok := RemoveHost(got, "me@box"); !ok || len(left) != 0 {
		t.Fatalf("remove: %v %v", left, ok)
	}
}

func TestClamp(t *testing.T) {
	two := []Area{{0, 0, 1920, 1040}, {1920, 0, 1280, 1024}}
	for _, c := range []struct{ in, want Anchor }{
		{Anchor{1000, 500}, Anchor{1000, 500}},   // inside: untouched
		{Anchor{50, 500}, Anchor{128, 500}},      // off the left edge
		{Anchor{1000, 20}, Anchor{1000, 144}},    // off the top
		{Anchor{1900, 2000}, Anchor{1900, 1040}}, // below the bottom
		{Anchor{3000, 600}, Anchor{3000, 600}},   // on the second monitor
		{Anchor{9000, 600}, Anchor{3200, 600}},   // far right: nearest monitor's edge
	} {
		if got := Clamp(c.in, 128, 144, two); got != c.want {
			t.Errorf("Clamp(%v) = %v, want %v", c.in, got, c.want)
		}
	}
	if got := Clamp(Anchor{1, 1}, 128, 144, nil); got != (Anchor{1, 1}) {
		t.Errorf("no areas changed anchor: %v", got)
	}
}
