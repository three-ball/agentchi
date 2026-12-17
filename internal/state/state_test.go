package state

import "testing"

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
