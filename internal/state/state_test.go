package state

import (
	"os"
	"testing"
	"time"
)

func TestTopPriority(t *testing.T) {
	s := NewStore()
	if got := s.Snapshot().Top; got != "sleep" {
		t.Fatalf("empty store top = %q, want sleep", got)
	}
	s.Apply(Event{SessionID: "a", Host: "h", Status: Working})
	s.Apply(Event{SessionID: "b", Host: "h", Status: Done})
	if got := s.Snapshot().Top; got != "working" {
		t.Fatalf("top = %q, want working", got)
	}
	s.Apply(Event{SessionID: "c", Host: "h", Status: Error})
	if got := s.Snapshot().Top; got != "error" {
		t.Fatalf("top = %q, want error", got)
	}
	s.Apply(Event{SessionID: "b", Host: "h", Status: Need})
	if got := s.Snapshot().Top; got != "need" {
		t.Fatalf("top = %q, want need", got)
	}
}

func TestEndRemovesSession(t *testing.T) {
	s := NewStore()
	s.Apply(Event{SessionID: "a", Host: "h", Status: Need})
	s.Apply(Event{SessionID: "a", Host: "h", End: true})
	if n := len(s.Snapshot().Sessions); n != 0 {
		t.Fatalf("sessions = %d, want 0", n)
	}
}

func TestSameIDOnTwoHostsAreSeparate(t *testing.T) {
	s := NewStore()
	s.Apply(Event{SessionID: "x", Host: "a", Status: Working})
	s.Apply(Event{SessionID: "x", Host: "b", Status: Done})
	if n := len(s.Snapshot().Sessions); n != 2 {
		t.Fatalf("sessions = %d, want 2", n)
	}
}

func TestEmptySessionIDIgnored(t *testing.T) {
	s := NewStore()
	s.Apply(Event{Status: Need})
	if n := len(s.Snapshot().Sessions); n != 0 {
		t.Fatalf("sessions = %d, want 0", n)
	}
}

func TestOnChange(t *testing.T) {
	s := NewStore()
	var got []Status
	s.OnChange(func(prev Status, ss Session) { got = append(got, prev+">"+ss.Status) })
	s.Apply(Event{SessionID: "a", Host: "h", Status: Working})
	s.Apply(Event{SessionID: "a", Host: "h", Status: Working}) // no change
	s.Apply(Event{SessionID: "a", Host: "h", Status: Need})
	want := []Status{">working", "working>need"}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestStopSetsAndClearsSummary(t *testing.T) {
	s := NewStore()
	s.Apply(Event{SessionID: "a", Host: "h", Hook: "Stop", Status: Done, Last: "## Title\n\nDone it."})
	if got := s.Snapshot().Sessions[0].Summary; got != "Done it." {
		t.Errorf("summary %q", got)
	}
	s.Apply(Event{SessionID: "a", Host: "h", Hook: "Stop", Status: Done})
	if got := s.Snapshot().Sessions[0].Summary; got != "" {
		t.Errorf("summary should clear, got %q", got)
	}
}

func TestGlassesFollowTests(t *testing.T) {
	s := NewStore()
	s.Apply(Event{SessionID: "a", Host: "h", Status: Working, Hook: "UserPromptSubmit"})
	s.Apply(Event{SessionID: "a", Host: "h", Status: Working, Hook: "PostToolUse", Test: "pass"})
	if !s.Snapshot().Sessions[0].Glasses {
		t.Fatal("no glasses after a passing test")
	}
	s.Apply(Event{SessionID: "a", Host: "h", Status: Working, Hook: "PostToolUseFailure", Test: "fail"})
	if s.Snapshot().Sessions[0].Glasses {
		t.Fatal("glasses stay after a failing test")
	}
	s.Apply(Event{SessionID: "a", Host: "h", Hook: "PostToolUse", Test: "pass"})
	s.Apply(Event{SessionID: "a", Host: "h", Status: Done, Hook: "Stop"})
	if !s.Snapshot().Sessions[0].Glasses {
		t.Fatal("glasses must last until done")
	}
	s.Apply(Event{SessionID: "a", Host: "h", Status: Working, Hook: "UserPromptSubmit"})
	if s.Snapshot().Sessions[0].Glasses {
		t.Fatal("a new prompt takes the glasses off")
	}
}

func TestTurnAndStarted(t *testing.T) {
	s := NewStore()
	t0 := time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)
	s.now = func() time.Time { return t0 }
	s.Apply(Event{SessionID: "a", Host: "h", Status: Idle, Hook: "SessionStart"})
	s.now = func() time.Time { return t0.Add(5 * time.Minute) }
	s.Apply(Event{SessionID: "a", Host: "h", Status: Working, Hook: "UserPromptSubmit"})
	got := s.Snapshot().Sessions[0]
	if !got.Started.Equal(t0) || !got.Turn.Equal(t0.Add(5*time.Minute)) {
		t.Fatalf("started %v turn %v", got.Started, got.Turn)
	}
}

func TestUsageAndToday(t *testing.T) {
	s := NewStore()
	s.Apply(Event{SessionID: "a", Host: "h", Status: Idle, Hook: "SessionStart"}) // fresh: counts in full
	s.Apply(Event{SessionID: "a", Host: "h", Status: Done, Hook: "Stop", Usage: map[string]Usage{"claude-sonnet-5-5": {In: 1_000_000, Out: 100_000}}})
	got := s.Snapshot()
	u := got.Sessions[0].Usage
	// 1M input at $3 + 100k output at $15 per million = $4.50
	if u == nil || u.Tokens() != 1_100_000 || u.Cost < 4.49 || u.Cost > 4.51 {
		t.Fatalf("usage %+v", u)
	}
	if got.Today.Tokens != 1_100_000 {
		t.Fatalf("today %+v", got.Today)
	}
	s.Apply(Event{SessionID: "a", Host: "h", Status: Done, Hook: "Stop", Usage: map[string]Usage{"claude-sonnet-5-5": {In: 1_000_000, Out: 200_000}}})
	if tok := s.Snapshot().Today.Tokens; tok != 1_200_000 {
		t.Fatalf("today after the second turn: %d", tok)
	}
	// A session that was already running when the app started only counts what it spends from now on.
	s.Apply(Event{SessionID: "b", Host: "h", Status: Working, Hook: "UserPromptSubmit"})
	s.Apply(Event{SessionID: "b", Host: "h", Status: Done, Hook: "Stop", Usage: map[string]Usage{"x": {In: 5_000_000}}})
	if tok := s.Snapshot().Today.Tokens; tok != 1_200_000 {
		t.Fatalf("old session counted: %d", tok)
	}
}

func TestPricesFile(t *testing.T) {
	p := DefaultPrices()
	if p.For("claude-opus-5-5") != (Price{5, 25}) || p.For("claude-haiku-5-5") != (Price{1, 5}) || p.For("mystery") != (Price{3, 15}) {
		t.Fatal("default prices")
	}
	f := t.TempDir() + "/prices.json"
	os.WriteFile(f, []byte(`{"opus":[10,50]}`), 0o644)
	if LoadPrices(f).For("claude-opus-5-5") != (Price{10, 50}) {
		t.Fatal("price file ignored")
	}
}
