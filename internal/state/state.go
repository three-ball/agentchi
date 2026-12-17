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
	Last      string // the agent's last message (only set by the event that carries it)
	Hook      string // the hook event name that produced this event, when known
	End       bool   // the session is gone, remove it
}

// Snapshot is what the frontend renders.
type Snapshot struct {
	// Top is the pet state: need > error > working > done > sleep.
	Top      string    `json:"top"`
	Sessions []Session `json:"sessions"`
}

// Store is a concurrency-safe registry of sessions.
type Store struct {
	mu       sync.Mutex
	sessions map[string]*Session
	now      func() time.Time
	subs     []func(prev Status, s Session)
}

// NewStore returns an empty store.
func NewStore() *Store {
	return &Store{sessions: map[string]*Session{}, now: time.Now}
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
	if e.End {
		delete(s.sessions, key)
		return
	}
	cur, ok := s.sessions[key]
	if !ok {
		cur = &Session{ID: e.SessionID, Host: e.Host}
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
				return Snapshot{Top: string(p), Sessions: out}
			}
		}
	}
	return Snapshot{Top: top, Sessions: out}
}

func rank(st Status) int {
	for i, p := range priority {
		if p == st {
			return i
		}
	}
	return len(priority)
}
