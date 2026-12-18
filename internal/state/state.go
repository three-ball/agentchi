// Package state keeps track of agent sessions and decides what the pet shows.
package state

import (
	"sort"
	"sync"
	"time"

	"github.com/three-ball/agentchi/internal/summary"
)

// Status is the user-facing state of one agent session.
type Status string

const (
	Idle    Status = "idle"
	Working Status = "working"
	Need    Status = "need"
	Done    Status = "done"
	Error   Status = "error"
)

// Session is one running agent session (for example one Claude Code session).
type Session struct {
	ID      string    `json:"id"`
	Name    string    `json:"name"`
	Host    string    `json:"host"`
	Agent   string    `json:"agent"` // "claude" or "codex"
	CWD     string    `json:"cwd"`
	Status  Status    `json:"status"`
	Since   time.Time `json:"since"`
	Message string    `json:"message,omitempty"`
	Last    string    `json:"last,omitempty"`    // the agent's last message, shown by the panel's peek
	Summary string    `json:"summary,omitempty"` // one line of Last, for the toast and the notification when a session finishes

	Started time.Time `json:"started"`           // when the session was first seen
	Turn    time.Time `json:"turn,omitempty"`    // when the current turn began (the last prompt)
	Glasses bool      `json:"glasses,omitempty"` // a test passed this turn: the pet wears sunglasses
	Usage   *Usage    `json:"usage,omitempty"`   // tokens and estimated cost of the whole session (set by the Stop hook)
	fresh   bool      // first seen at SessionStart, so its usage counts towards today in full
}

// Event is a normalized status change coming from an agent adapter.
type Event struct {
	SessionID string
	Name      string
	Host      string
	Agent     string
	CWD       string
	Status    Status
	Message   string
	Last      string           // the agent's last message (only set by the event that carries it)
	Hook      string           // the hook event name that produced this event, when known
	Test      string           // "pass" or "fail" when the event is the result of a test command
	Usage     map[string]Usage // per model, from the Stop hook: the session's total so far
	End       bool             // the session is gone, remove it
}

// Snapshot is what the frontend renders.
type Snapshot struct {
	// Top is the pet state: need > error > working > done > sleep.
	Top      string    `json:"top"`
	Sessions []Session `json:"sessions"`
	// LastActive is the last time any hook event arrived (or when the app started): the pet gets hungry when it is old.
	LastActive time.Time `json:"lastActive"`
	Today      Total     `json:"today"` // tokens and cost spent today, over every session seen since the app started
}

// Store is a concurrency-safe registry of sessions.
type Store struct {
	mu       sync.Mutex
	sessions map[string]*Session
	now      func() time.Time
	subs     []func(prev Status, s Session)
	last     time.Time
	day      string
	today    Total
	prices   Prices
}

// NewStore returns an empty store.
func NewStore() *Store {
	return &Store{sessions: map[string]*Session{}, now: time.Now, last: time.Now(), prices: DefaultPrices()}
}

// SetPrices replaces the price table used for cost estimates.
func (s *Store) SetPrices(p Prices) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.prices = p
}

// Active reports whether any session is working or waiting for the user.
func (s *Store) Active() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, v := range s.sessions {
		if v.Status == Working || v.Status == Need {
			return true
		}
	}
	return false
}

// OnChange registers fn to be called (outside the store lock) whenever a
// session's status changes. prev is empty for a session seen for the first time.
func (s *Store) OnChange(fn func(prev Status, s Session)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.subs = append(s.subs, fn)
}

// Apply merges one event into the store.
func (s *Store) Apply(e Event) {
	if e.SessionID == "" {
		return
	}
	prev, now, changed, subs := s.apply(e)
	if changed {
		for _, fn := range subs {
			fn(prev, now)
		}
	}
}

func (s *Store) apply(e Event) (prev Status, now Session, changed bool, subs []func(Status, Session)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := e.Host + "/" + e.SessionID
	s.last = s.now()
	if e.End {
		delete(s.sessions, key)
		return
	}
	cur, ok := s.sessions[key]
	if !ok {
		cur = &Session{ID: e.SessionID, Host: e.Host, Started: s.now(), fresh: e.Hook == "SessionStart"}
		s.sessions[key] = cur
	}
	prev = cur.Status
	if e.Name != "" {
		cur.Name = e.Name
	}
	if e.Agent != "" {
		cur.Agent = e.Agent
	}
	if e.CWD != "" {
		cur.CWD = e.CWD
	}
	if e.Status != "" && e.Status != cur.Status {
		cur.Status = e.Status
		cur.Since = s.now()
	}
	cur.Message = e.Message
	switch e.Hook {
	case "UserPromptSubmit":
		cur.Turn, cur.Glasses = s.now(), false
	case "Stop", "StopFailure":
		if cur.Turn.IsZero() {
			cur.Turn = cur.Started
		}
	}
	switch e.Test {
	case "pass":
		cur.Glasses = true
	case "fail":
		cur.Glasses = false
	}
	if e.Usage != nil {
		s.addUsage(cur, e.Usage)
	}
	if e.Last != "" {
		cur.Last = e.Last
	}
	if e.Hook == "Stop" { // a Stop without a message must not keep the previous answer's summary
		cur.Summary = summary.First(e.Last, 200)
	}
	if cur.Status == "" {
		cur.Status = Idle
		cur.Since = s.now()
	}
	return prev, *cur, cur.Status != prev, append([]func(Status, Session){}, s.subs...)
}

var priority = []Status{Need, Error, Working, Done}

// Snapshot returns a sorted copy of the sessions and the pet state.
func (s *Store) Snapshot() Snapshot {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Session, 0, len(s.sessions))
	for _, v := range s.sessions {
		out = append(out, *v)
	}
	sort.Slice(out, func(i, j int) bool {
		if ri, rj := rank(out[i].Status), rank(out[j].Status); ri != rj {
			return ri < rj
		}
		return out[i].Host+out[i].Name+out[i].ID < out[j].Host+out[j].Name+out[j].ID
	})
	top := "sleep"
	for _, p := range priority {
		for _, v := range out {
			if v.Status == p {
				return Snapshot{Top: string(p), Sessions: out, LastActive: s.last, Today: s.today}
			}
		}
	}
	return Snapshot{Top: top, Sessions: out, LastActive: s.last, Today: s.today}
}

func rank(st Status) int {
	for i, p := range priority {
		if p == st {
			return i
		}
	}
	return len(priority)
}
