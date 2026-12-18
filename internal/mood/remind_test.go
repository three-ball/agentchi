package mood

import (
	"path/filepath"
	"testing"
	"time"
	"unicode/utf8"
)

func slots() []Slot {
	return []Slot{{"lunch", "12:00", Lunch}, {"leave", "17:30", Leave}}
}

func at(day, hm string) time.Time {
	t, _ := time.ParseInLocation("2006-01-02 15:04", day+" "+hm, time.Local)
	return t
}

// 2026-12-18 is a Friday, 2026-12-19 a Saturday.
func TestDueOncePerDay(t *testing.T) {
	r := NewReminder("")
	if _, ok := r.Due(at("2026-12-18", "11:59"), slots(), "en", false); ok {
		t.Fatal("fired before 12:00")
	}
	f, ok := r.Due(at("2026-12-18", "12:00"), slots(), "vi", false)
	if !ok || f.Kind != "lunch" || f.Title == "" {
		t.Fatalf("got %+v %v", f, ok)
	}
	if _, ok := r.Due(at("2026-12-18", "12:05"), slots(), "vi", false); ok {
		t.Fatal("fired twice")
	}
	if f, ok := r.Due(at("2026-12-18", "17:30"), slots(), "en", false); !ok || f.Kind != "leave" {
		t.Fatalf("leave: %+v %v", f, ok)
	}
}

func TestWeekendAndLate(t *testing.T) {
	r := NewReminder("")
	if _, ok := r.Due(at("2026-12-19", "12:00"), slots(), "en", false); ok {
		t.Fatal("fired on Saturday")
	}
	if _, ok := r.Due(at("2026-12-18", "12:31"), slots(), "en", false); ok {
		t.Fatal("showed a reminder 31 minutes late")
	}
	if f, ok := NewReminder("").Due(at("2026-12-18", "12:29"), slots(), "en", false); !ok {
		t.Fatalf("catch-up within 30 minutes failed: %+v", f)
	}
}

func TestOffSlot(t *testing.T) {
	r := NewReminder("")
	if _, ok := r.Due(at("2026-12-18", "12:00"), []Slot{{"lunch", "", Lunch}}, "en", false); ok {
		t.Fatal("fired while off")
	}
}

func TestR5NeedsActiveSession(t *testing.T) {
	for i := 0; i < 50; i++ {
		f, ok := NewReminder("").Due(at("2026-12-18", "17:30"), slots(), "en", false)
		if !ok || f.Title == "Claude still working?" {
			t.Fatalf("R5 without a running session: %+v", f)
		}
	}
	seen := false
	for i := 0; i < 200 && !seen; i++ {
		f, _ := NewReminder("").Due(at("2026-12-18", "17:30"), slots(), "en", true)
		seen = f.Title == "Claude still working?"
	}
	if !seen {
		t.Fatal("R5 never chosen with a running session")
	}
}

func TestNoRepeatNextDay(t *testing.T) {
	p := filepath.Join(t.TempDir(), "r.json")
	r := NewReminder(p)
	prev := ""
	for _, day := range []string{"2026-12-14", "2026-12-15", "2026-12-16", "2026-12-17", "2026-12-18"} {
		f, ok := r.Due(at(day, "12:00"), slots(), "en", false)
		if !ok || f.Title == prev {
			t.Fatalf("%s: %+v repeats %q", day, f, prev)
		}
		prev = f.Title
		r = NewReminder(p) // state survives a restart
	}
}

func TestLinesFitToast(t *testing.T) {
	for _, l := range append(append([]Line{}, Lunch...), Leave...) {
		for _, s := range []string{l.EnT, l.EnS, l.ViT, l.ViS} {
			if n := utf8.RuneCountInString(s); n > 26 {
				t.Errorf("%s %q has %d characters, the toast fits 26", l.ID, s, n)
			}
		}
	}
}
