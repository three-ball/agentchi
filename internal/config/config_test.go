package config

import (
	"path/filepath"
	"strings"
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

func TestPlace(t *testing.T) {
	// Three monitors side by side, 1920x1080 each (like Vincent's desk).
	areas := []Area{{0, 0, 1920, 1080}, {1920, 0, 1920, 1080}, {3840, 0, 1920, 1080}}
	const W, H = 431, 400
	pet := func(x, y int) Rect { return Rect{x, y, 128, 144} }
	cases := []struct {
		name string
		home Rect
		want Layout
	}{
		{"middle of the screen grows up-left", pet(900, 700), Layout{X: 900 + 128 - W, Y: 700 + 144 - H}},
		{"top edge flips down", pet(900, 0), Layout{X: 900 + 128 - W, Y: 0, FlipY: true}},
		{"left edge flips right", pet(0, 700), Layout{X: 0, Y: 700 + 144 - H, FlipX: true}},
		{"top-left corner flips both", pet(0, 0), Layout{X: 0, Y: 0, FlipX: true, FlipY: true}},
		{"right edge needs no flip", pet(1920-128, 700), Layout{X: 1920 - W, Y: 700 + 144 - H}},
		// Pet at the left edge of monitor 2: monitor 1 is next to it, but the panel must not land there.
		{"second monitor left edge", pet(1920, 700), Layout{X: 1920, Y: 700 + 144 - H, FlipX: true}},
		{"second monitor top-right", pet(3840-128, 10), Layout{X: 3840 - W, Y: 10, FlipY: true}},
	}
	for _, c := range cases {
		if got := Place(c.home, W, H, areas); got != c.want {
			t.Errorf("%s: got %+v, want %+v", c.name, got, c.want)
		}
	}
	// Only the pet shown: the window is the home rectangle, in every corner.
	for _, h := range []Rect{pet(0, 0), pet(1792, 936), pet(900, 500)} {
		if l := Place(h, 128, 144, areas[:1]); l.X != h.X || l.Y != h.Y || l.FlipX || l.FlipY {
			t.Errorf("pet-only at %+v: got %+v", h, l)
		}
	}
	// Bigger than the screen: stays inside as far as it can, never panics.
	if l := Place(pet(0, 0), 3000, 2000, areas[:1]); l.X != 0 || l.Y != 0 {
		t.Errorf("oversized: got %+v", l)
	}
	if l := Place(pet(5, 5), W, H, nil); l.X != 5+128-W {
		t.Errorf("no areas: got %+v", l)
	}
}

func TestSettings(t *testing.T) {
	p := filepath.Join(t.TempDir(), "sub", "settings.json")
	if s := LoadSettings(p); s.Lang != "" || s.Scale != DefaultScale {
		t.Fatalf("missing file: %+v", s)
	}
	if err := SaveSettings(p, Settings{Lang: "vi", Scale: 6, Theme: "jelly", Sound: "low"}); err != nil {
		t.Fatal(err)
	}
	if s := LoadSettings(p); s.Lang != "vi" || s.Scale != 6 || s.Theme != "jelly" || s.Sound != "low" {
		t.Fatalf("round trip: %+v", s)
	}
	// Unknown values fall back instead of breaking the app.
	if s := (Settings{Lang: "fr", Scale: 9, Theme: "x", Sound: "y"}).Normalize(); s.Lang != "" || s.Scale != DefaultScale || s.Theme != DefaultTheme || s.Sound != DefaultSound {
		t.Fatalf("normalize: %+v", s)
	}
}

// The real three-monitor desk this was built on: a portrait monitor on the left (rotated), a 1440p one on top
// and a laptop below it, all in one X pixel space (the DPI differs per monitor, the coordinates do not).
// The two right-hand monitors leave a hole at the bottom right.
var desk = []Area{{X: 1080, Y: 1440, W: 1920, H: 1161}, {X: 1080, Y: 40, W: 2560, H: 1400}, {X: 0, Y: 0, W: 1080, H: 1920}}

func TestPlaceAndClampAcrossMonitors(t *testing.T) {
	// Dropped in the hole below the 1440p monitor: pulled to the nearest monitor, not left floating.
	a := Clamp(Anchor{Right: 3500, Bottom: 2000}, 128, 144, desk)
	if a.Right != 3000 || a.Bottom != 2000 {
		t.Fatalf("hole: %+v", a)
	}
	// Dropped across the seam between the portrait and the laptop: it stays whole on one monitor.
	a = Clamp(Anchor{Right: 1100, Bottom: 1700}, 128, 144, desk)
	if a.Right-128 < 0 || (a.Right-128 < 1080 && a.Right > 1080) {
		t.Fatalf("seam: %+v", a)
	}
	// Pet in the left edge of the laptop: the panel flips right but stays on the laptop, not on the portrait monitor.
	home := Rect{X: 1080 + 8, Y: 2400, W: 128, H: 144}
	l := Place(home, 400, 300, desk)
	if !l.FlipX || l.X < 1080 {
		t.Fatalf("laptop left edge: %+v", l)
	}
	// Pet at the top of the portrait monitor: panel flips down.
	if l := Place(Rect{X: 900, Y: 0, W: 128, H: 144}, 400, 300, desk); !l.FlipY || l.Y != 0 {
		t.Fatalf("portrait top: %+v", l)
	}
}

func TestReplyTemplates(t *testing.T) {
	if got := (Settings{}).Templates(); len(got) != len(DefaultReplies) || got[0].Label != "LGTM" || got[1].Label != "Commit & Push" {
		t.Fatalf("defaults %+v", got)
	}
	s := Settings{ReplyTemplates: []string{"Ship | commit and push", "  ", "plain text", "| only text", "label |"}}.Normalize()
	if len(s.ReplyTemplates) != 4 {
		t.Fatalf("blank line kept: %q", s.ReplyTemplates)
	}
	got := s.Templates()
	want := []Template{{"Ship", "commit and push"}, {"plain text", "plain text"}, {"only text", "only text"}, {"label", "label"}}
	for i, w := range want {
		if got[i] != w {
			t.Errorf("%d: %+v want %+v", i, got[i], w)
		}
	}
	long := Settings{ReplyTemplates: []string{strings.Repeat("é", 100)}}.Templates()[0]
	if len([]rune(long.Label)) != MaxLabelRunes {
		t.Fatalf("label %d runes", len([]rune(long.Label)))
	}
	many := Settings{ReplyTemplates: []string{"1", "2", "3", "4", "5", "6", "7", "8"}}.Normalize()
	if len(many.ReplyTemplates) != MaxTemplates {
		t.Fatalf("%d templates kept", len(many.ReplyTemplates))
	}
}

func TestReplySeconds(t *testing.T) {
	for in, want := range map[int]int{0: 30, -1: 0, 15: 15, 120: 120} {
		if got := (Settings{ReplyWait: in}).ReplySeconds(); got != want {
			t.Errorf("wait %d: %d want %d", in, got, want)
		}
	}
	if (Settings{ReplyWait: 7}).Normalize().ReplyWait != 0 {
		t.Fatal("unknown wait kept")
	}
}
