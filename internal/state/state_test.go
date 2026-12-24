package state

import (
	"os"
	"sync"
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

func clockStore(now *time.Time) *Store {
	s := NewStore()
	s.now = func() time.Time { return *now }
	return s
}

func TestExhaustedFromRateLimit(t *testing.T) {
	now := time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)
	s := clockStore(&now)
	reset := now.Add(90 * time.Minute)
	s.SetQuota(Quota{FiveHour: &Window{Used: 100, ResetsAt: reset}, SevenDay: &Window{Used: 40, ResetsAt: now.Add(48 * time.Hour)}})
	s.Apply(Event{SessionID: "a", Host: "h", Hook: "StopFailure", Status: Error, Error: "rate_limit"})
	s.Apply(Event{SessionID: "b", Host: "h", Hook: "StopFailure", Status: Error, Error: "server_error"})
	snap := s.Snapshot()
	if snap.Top != "error" || snap.Exhausted { // one real error: the pet is hurt, not exhausted
		t.Fatalf("top %s exhausted %v", snap.Top, snap.Exhausted)
	}
	s.Apply(Event{SessionID: "b", Host: "h", Hook: "UserPromptSubmit", Status: Working})
	s.Apply(Event{SessionID: "b", Host: "h", Hook: "Stop", Status: Done})
	snap = s.Snapshot()
	var a Session
	for _, x := range snap.Sessions {
		if x.ID == "a" {
			a = x
		}
	}
	if !snap.Exhausted || !a.Exhausted || !a.Until.Equal(reset) || snap.Quota == nil || snap.Quota.FiveHour.Used != 100 {
		t.Fatalf("%+v %+v", snap, a)
	}
	now = reset.Add(time.Second) // the quota is back
	snap = s.Snapshot()
	if snap.Exhausted || snap.Top == "error" || snap.Quota != nil && snap.Quota.FiveHour != nil {
		t.Fatalf("after reset: %+v", snap)
	}
	// Without data the pet stays exhausted until a prompt arrives.
	s2 := NewStore()
	s2.Apply(Event{SessionID: "a", Host: "h", Hook: "StopFailure", Status: Error, Error: "rate_limit"})
	if sn := s2.Snapshot(); !sn.Exhausted || !sn.Sessions[0].Until.IsZero() {
		t.Fatalf("%+v", sn)
	}
	s2.Apply(Event{SessionID: "a", Host: "h", Hook: "UserPromptSubmit", Status: Working})
	if sn := s2.Snapshot(); sn.Exhausted || sn.Sessions[0].Exhausted {
		t.Fatalf("%+v", sn)
	}
}

func TestCompactAndSubagents(t *testing.T) {
	now := time.Now()
	s := clockStore(&now)
	s.Apply(Event{SessionID: "a", Host: "h", Status: Working, Hook: "UserPromptSubmit"})
	s.Apply(Event{SessionID: "a", Host: "h", Hook: "PreCompact"})
	if x := s.Snapshot().Sessions[0]; !x.Compacting || x.Status != Working {
		t.Fatalf("%+v", x)
	}
	s.Apply(Event{SessionID: "a", Host: "h", Hook: "PostCompact"})
	if x := s.Snapshot().Sessions[0]; x.Compacting || x.Burps != 1 {
		t.Fatalf("%+v", x)
	}
	s.Apply(Event{SessionID: "a", Host: "h", Hook: "PostCompact"}) // a stray one is no burp
	if x := s.Snapshot().Sessions[0]; x.Burps != 1 {
		t.Fatalf("burps %d", x.Burps)
	}
	s.Apply(Event{SessionID: "a", Host: "h", Hook: "PreCompact"})
	now = now.Add(11 * time.Minute) // PostCompact never came
	if x := s.Snapshot().Sessions[0]; x.Compacting {
		t.Fatal("stuck full")
	}
	s.Apply(Event{SessionID: "a", Host: "h", Hook: "SubagentStart", AgentID: "x1"})
	s.Apply(Event{SessionID: "a", Host: "h", Hook: "SubagentStart", AgentID: "x2"})
	if x := s.Snapshot().Sessions[0]; len(x.Subagents) != 2 || x.Status != Working {
		t.Fatalf("%+v", x)
	}
	s.Apply(Event{SessionID: "a", Host: "h", Hook: "SubagentStop", AgentID: "x1"})
	if x := s.Snapshot().Sessions[0]; len(x.Subagents) != 1 || x.Subagents[0] != "x2" {
		t.Fatalf("%+v", x)
	}
	now = now.Add(4 * time.Hour) // SubagentStop never came
	if x := s.Snapshot().Sessions[0]; len(x.Subagents) != 0 {
		t.Fatalf("%+v", x)
	}
}

// A Stop ends the turn, so no subagent can still be running even if its SubagentStop never arrived.
func TestStopClearsSubagents(t *testing.T) {
	s := NewStore()
	s.Apply(Event{SessionID: "a", Status: Working, Hook: "UserPromptSubmit"})
	s.Apply(Event{SessionID: "a", Hook: "SubagentStart", AgentID: "x1"})
	s.Apply(Event{SessionID: "a", Hook: "SubagentStart", AgentID: "x2"})
	if n := len(s.Snapshot().Sessions[0].Subagents); n != 2 {
		t.Fatalf("subagents = %d", n)
	}
	s.Apply(Event{SessionID: "a", Status: Done, Hook: "Stop"})
	if n := len(s.Snapshot().Sessions[0].Subagents); n != 0 {
		t.Fatalf("after Stop: %d subagents", n)
	}
}

func TestToolCheersAndNote(t *testing.T) {
	s := NewStore()
	now := time.Now()
	s.now = func() time.Time { return now }
	var saved map[string]string
	var mu sync.Mutex
	s.LoadNotes(nil, func(m map[string]string) { mu.Lock(); saved = m; mu.Unlock() })
	s.Apply(Event{SessionID: "a", Host: "h", Status: Working, Hook: "UserPromptSubmit"})
	if !s.SetNote("h", "a", "  test on Mint ") || s.SetNote("h", "nope", "x") {
		t.Fatal("a note needs a known session")
	}
	s.Apply(Event{SessionID: "a", Host: "h", Status: Working, Hook: "PostToolUse", Tool: "edit"})
	s.Apply(Event{SessionID: "a", Host: "h", Status: Working, Hook: "PostToolUse", Tool: "run", Git: "push"})
	got := s.Snapshot().Sessions[0]
	if got.Tool != "run" || got.Cheers != 1 || got.CheerKind != "push" || got.Note != "test on Mint" {
		t.Fatalf("got %+v", got)
	}
	now = now.Add(31 * time.Second)
	if s.Snapshot().Sessions[0].Tool != "" {
		t.Fatal("the prop must expire")
	}
	s.Apply(Event{SessionID: "a", Host: "h", Status: Done, Hook: "Stop"})
	got = s.Snapshot().Sessions[0]
	if got.Reminded != "test on Mint" || got.RemindSeq != 1 || got.Note != "" || got.Tool != "" {
		t.Fatalf("after stop: %+v", got)
	}
	s.Apply(Event{SessionID: "a", Host: "h", Status: Done, Hook: "Stop"})
	if s.Snapshot().Sessions[0].RemindSeq != 1 {
		t.Fatal("a note is handed back once")
	}
	time.Sleep(20 * time.Millisecond)
	mu.Lock()
	defer mu.Unlock()
	if len(saved) != 0 {
		t.Fatalf("saved notes should be empty: %v", saved)
	}
}

func TestSilentCodexWorkingSessionGoesIdle(t *testing.T) {
	s := NewStore()
	now := time.Now()
	s.now = func() time.Time { return now }
	s.Apply(Event{SessionID: "a", Host: "h", Agent: "codex", Status: Working, Hook: "PreToolUse"})
	s.Apply(Event{SessionID: "b", Host: "h", Agent: "claude", Status: Working, Hook: "PreToolUse"})
	now = now.Add(codexSilentMax + time.Minute)
	for _, v := range s.Snapshot().Sessions {
		want := Working
		if v.Agent == "codex" {
			want = Idle
		}
		if v.Status != want {
			t.Fatalf("%s: %s, want %s", v.Agent, v.Status, want)
		}
	}
}
