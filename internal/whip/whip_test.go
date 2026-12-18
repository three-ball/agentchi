package whip

import (
	"strings"
	"testing"
	"time"
)

type clock struct{ t time.Time }

func (c *clock) now() time.Time      { return c.t }
func (c *clock) add(d time.Duration) { c.t = c.t.Add(d) }
func newTest() (*Whip, *clock)       { c := &clock{time.Unix(1_000_000, 0)}; return NewClock(c.now), c }

func TestComboWithinBurst(t *testing.T) {
	w, c := newTest()
	for i, want := range []int{0, 2, 3, 4, 5, 5} {
		r := w.Hit(nil, false)
		if r.Combo != want || r.Hits != i+1 {
			t.Fatalf("hit %d: %+v, want combo %d", i+1, r, want)
		}
		c.add(2 * time.Second)
	}
	c.add(10 * time.Second) // a long pause: new burst
	if r := w.Hit(nil, false); r.Hits != 1 || r.Combo != 0 {
		t.Fatalf("after pause: %+v", r)
	}
}

func TestHurryPerBurstMax3(t *testing.T) {
	w, c := newTest()
	k := []string{"h/s"}
	for burst, want := range []int{1, 2, 3, 3} {
		w.Hit(k, true)
		w.Hit(k, true) // same burst: no extra level
		if got := w.Level("h/s"); got != want {
			t.Fatalf("burst %d: hurry %d, want %d", burst+1, got, want)
		}
		c.add(11 * time.Second)
	}
	w.Reset("h/s")
	if w.Level("h/s") != 0 || w.Take("h/s") != "" {
		t.Fatal("reset should clear the level")
	}
}

func TestFakeModeNeverHurries(t *testing.T) {
	w, _ := newTest()
	w.Hit([]string{"a"}, false)
	if w.Level("a") != 0 || w.Take("a") != "" {
		t.Fatal("fake whip must not set a level")
	}
}

func TestTakeRulesOnceThenLine(t *testing.T) {
	w, c := newTest()
	w.Hit([]string{"a"}, true)
	first := w.Take("a")
	if !strings.Contains(first, "Never skip required checks") || !strings.HasSuffix(first, "Hurry 1/3.") {
		t.Fatalf("first: %q", first)
	}
	if w.Take("a") != "" {
		t.Fatal("delivered twice")
	}
	c.add(11 * time.Second)
	w.Hit([]string{"a"}, true)
	if got := w.Take("a"); got != "Hurry 2/3." {
		t.Fatalf("second: %q", got)
	}
	if n := w.LastNotice(); n.Seq != 2 || n.Level != 2 {
		t.Fatalf("notice %+v", n)
	}
	w.Reset("a")
	c.add(11 * time.Second)
	w.Hit([]string{"a"}, true)
	if got := w.Take("a"); !strings.HasPrefix(got, "Agentchi whip") {
		t.Fatalf("rules again after a new turn: %q", got)
	}
}

func TestStrikeAfter15AndShake(t *testing.T) {
	w, c := newTest()
	var r Result
	for i := 1; i <= StrikeAfter; i++ {
		if r = w.Hit(nil, false); r.Strike {
			t.Fatalf("hit %d must not strike", i)
		}
		c.add(300 * time.Millisecond)
	}
	if r = w.Hit(nil, false); !r.Strike {
		t.Fatalf("hit 16 must strike: %+v", r)
	}
	c.add(3 * time.Second)
	if r = w.Hit([]string{"a"}, true); !r.Shake || r.Strike || w.Level("a") != 0 {
		t.Fatalf("on strike the hit is refused: %+v", r)
	}
	c.add(8 * time.Second) // 11 s after the strike began
	if r = w.Hit(nil, false); r.Shake || r.Hits != 1 {
		t.Fatalf("after the strike: %+v", r)
	}
}

func TestExactly15HitsNoStrike(t *testing.T) {
	w, _ := newTest()
	for i := 0; i < StrikeAfter; i++ {
		if w.Hit(nil, false).Strike {
			t.Fatal("15 hits are allowed")
		}
	}
}
