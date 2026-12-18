// Package mood decides when Mochi reminds the user to eat lunch or go home, and what it says.
package mood

import (
	"encoding/json"
	"math/rand/v2"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Line is one reminder in both languages: Title is the first (coloured) toast line, Sub the second. Each fits 26 characters.
type Line struct {
	ID         string
	EnT, EnS   string
	ViT, ViS   string
	NeedActive bool // only used while a session is running
}

// Lunch is the 12:00 reminder (board "Đề xuất v0.7" L1 to L5).
var Lunch = []Line{
	{ID: "L1", EnT: `git commit -m "lunch"`, EnS: "Code later. Eat now.", ViT: `git commit -m "đi ăn"`, ViS: "Code để đó, cơm không đợi"},
	{ID: "L2", EnT: "404: Lunch not found", EnS: "Go find it, human.", ViT: "404: Không tìm thấy cơm", ViS: "Đi kiếm liền đi sen ơi"},
	{ID: "L3", EnT: "AI can wait. Rice can't.", EnS: "12:00 · lunch time", ViT: "AI đợi được, cơm thì không", ViS: "12:00 · tới giờ ăn rồi"},
	{ID: "L4", EnT: "while (hungry) eat();", EnS: "Lunch break unlocked", ViT: "while (đói) ăn();", ViS: "Đã mở khoá giờ nghỉ trưa"},
	{ID: "L5", EnT: "Mochi.exe stopped: hungry", EnS: "Fix: feed the human", ViT: "Mochi.exe ngừng: đói", ViS: "Cách sửa: cho sen ăn trước"},
}

// Leave is the 17:30 reminder (R1 to R5). R5 only appears while an agent is still running.
var Leave = []Line{
	{ID: "R1", EnT: "git push origin home", EnS: "17:30 · ship yourself out", ViT: "git push origin nhà", ViS: "Đừng bán mạng cho tư bản"},
	{ID: "R2", EnT: "It works on my machine.", EnS: "Leave it there. Go home.", ViT: "Máy tao chạy ngon rồi.", ViS: "Để đó mai tính, về thôi"},
	{ID: "R3", EnT: "Overtime is a bug", EnS: "not a feature. Go home.", ViT: "Tăng ca là bug nha", ViS: "không phải feature đâu"},
	{ID: "R4", EnT: "sudo shutdown -h now", EnS: "Yes, you. Bye!", ViT: "sudo shutdown -h now", ViS: "Nói sen đó. Về đi!"},
	{ID: "R5", EnT: "Claude still working?", EnS: "Let it cook. You go home.", ViT: "Claude còn đang làm hả?", ViS: "Kệ nó, sen về trước đi", NeedActive: true},
}

// MaxLate is how long after its time a missed reminder (the computer slept) is still shown.
const MaxLate = 30 * time.Minute

// Slot is one reminder of the day.
type Slot struct {
	Kind  string // "lunch" or "leave"
	At    string // "HH:MM", empty when switched off
	Lines []Line
}

// Fired is a reminder that is due now.
type Fired struct {
	Kind       string
	Title, Sub string
}

// Reminder remembers which reminders already fired today and which line each used last time, so no line repeats
// two working days in a row. The state is kept in a small JSON file.
type Reminder struct {
	mu   sync.Mutex
	path string
	St   struct {
		Day  string            `json:"day"`  // date of Fired
		Done map[string]bool   `json:"done"` // kind -> fired on Day
		Last map[string]string `json:"last"` // kind -> line id used on the previous firing
	}
	rnd func(n int) int
}

// NewReminder loads the state at path ("" keeps it in memory only).
func NewReminder(path string) *Reminder {
	r := &Reminder{path: path, rnd: rand.IntN}
	if path != "" {
		if b, err := os.ReadFile(path); err == nil {
			_ = json.Unmarshal(b, &r.St)
		}
	}
	if r.St.Done == nil {
		r.St.Done = map[string]bool{}
	}
	if r.St.Last == nil {
		r.St.Last = map[string]string{}
	}
	return r
}

// DefaultPath is ~/.config/agentchi/reminders.json.
func DefaultPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "agentchi", "reminders.json")
}

// Workday reports whether t falls on Monday to Friday.
func Workday(t time.Time) bool { return t.Weekday() != time.Saturday && t.Weekday() != time.Sunday }

// Due returns the reminder to show at now, if any: a slot that is switched on, on a workday, whose time has come
// within MaxLate, and that has not fired today. active says whether an agent is running (it unlocks R5).
func (r *Reminder) Due(now time.Time, slots []Slot, lang string, active bool) (Fired, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !Workday(now) {
		return Fired{}, false
	}
	day := now.Format(time.DateOnly)
	if r.St.Day != day {
		r.St.Day, r.St.Done = day, map[string]bool{}
	}
	for _, sl := range slots {
		if sl.At == "" || r.St.Done[sl.Kind] {
			continue
		}
		at, err := time.ParseInLocation("15:04", sl.At, now.Location())
		if err != nil {
			continue
		}
		due := time.Date(now.Year(), now.Month(), now.Day(), at.Hour(), at.Minute(), 0, 0, now.Location())
		if now.Before(due) {
			continue
		}
		r.St.Done[sl.Kind] = true // a missed reminder is dropped, never shown late
		if now.Sub(due) > MaxLate {
			r.save()
			continue
		}
		var pool []Line
		for _, l := range sl.Lines {
			if (!l.NeedActive || active) && l.ID != r.St.Last[sl.Kind] {
				pool = append(pool, l)
			}
		}
		if len(pool) == 0 {
			pool = sl.Lines[:1]
		}
		l := pool[r.rnd(len(pool))]
		r.St.Last[sl.Kind] = l.ID
		r.save()
		if lang == "vi" {
			return Fired{sl.Kind, l.ViT, l.ViS}, true
		}
		return Fired{sl.Kind, l.EnT, l.EnS}, true
	}
	return Fired{}, false
}

func (r *Reminder) save() {
	if r.path == "" {
		return
	}
	if err := os.MkdirAll(filepath.Dir(r.path), 0o755); err != nil {
		return
	}
	b, _ := json.Marshal(r.St)
	_ = os.WriteFile(r.path, b, 0o644)
}
