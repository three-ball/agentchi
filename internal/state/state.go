// Package state keeps track of agent sessions and decides what the pet shows.
package state

import (
	"sort"
	"strings"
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
	Turn    time.Time `json:"turn,omitzero"`     // when the current turn began (the last prompt)
	Glasses bool      `json:"glasses,omitempty"` // a test passed this turn: the pet wears sunglasses
	Usage   *Usage    `json:"usage,omitempty"`   // tokens and estimated cost of the whole session (set by the Stop hook)
	fresh   bool      // first seen at SessionStart, so its usage counts towards today in full

	Exhausted  bool      `json:"exhausted,omitempty"`  // the turn ended on a rate limit (StopFailure rate_limit): the quota is used up
	Until      time.Time `json:"until,omitzero"`       // when the quota comes back, if the status line told us
	Compacting bool      `json:"compacting,omitempty"` // Claude is compacting its context (between PreCompact and PostCompact)
	Burps      int       `json:"burps,omitempty"`      // compactions finished, counted: a change means "burp now"
	Subagents  []string  `json:"subagents,omitempty"`  // ids of the subagents that are running

	Tool      string `json:"tool,omitempty"`      // what the agent is busy with: "read", "edit", "run" or "search" (the last tool that finished, while it is recent)
	Cheers    int    `json:"cheers,omitempty"`    // commits and pushes the agent made, counted: a change means "confetti now"
	CheerKind string `json:"cheerKind,omitempty"` // "commit" or "push": the last one
	Note      string `json:"note,omitempty"`      // the user's note for this session: shown again when the session finishes
	Reminded  string `json:"reminded,omitempty"`  // the note that was just handed back (the session finished)
	RemindSeq int    `json:"remindSeq,omitempty"` // grows with every note handed back
	toolAt    time.Time
	seenAt    time.Time // the last hook event of this session
	compactAt time.Time
	agents    map[string]time.Time // running subagents and when they started
}

// Staleness limits: a missing PostCompact or SubagentStop must not leave the pet full or crowded for ever.
const (
	compactMax  = 10 * time.Minute
	subagentMax = 3 * time.Hour
	toolMax     = 30 * time.Second // a prop stays this long after the last tool finished
	// A Codex session that is Working but silent for this long is taken as gone (Esc, closed app, killed terminal and
	// helper sessions send no Stop). Any tool that finishes or starts is an event, so only one tool running this long trips it.
	codexSilentMax = 30 * time.Minute
)

// Window is one rate-limit window of the account (Claude Code's status line reports the 5 hour and the 7 day one).
type Window struct {
	Used     float64   `json:"used"` // percent, 0 to 100
	ResetsAt time.Time `json:"resetsAt"`
}

// Quota is the latest rate-limit data of the account, from the status line of any Claude Code session.
type Quota struct {
	FiveHour *Window   `json:"fiveHour,omitempty"`
	SevenDay *Window   `json:"sevenDay,omitempty"`
	At       time.Time `json:"at"`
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
	Error     string           // StopFailure: the error type ("rate_limit", "server_error", ...)
	AgentID   string           // SubagentStart and SubagentStop: the subagent
	Test      string           // "pass" or "fail" when the event is the result of a test command
	Tool      string           // what the tool of this event does: "read", "edit", "run" or "search" ("" for any other tool)
	Git       string           // "commit" or "push" when the event is a git commit or push that went through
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
	// Exhausted is true when the top state is "error" only because of rate limits: the pet shows the exhausted pose.
	Exhausted bool   `json:"exhausted,omitempty"`
	Quota     *Quota `json:"quota,omitempty"` // the windows that have not reset yet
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
	quota    Quota
	notes    map[string]string // per-session notes by host/id
	onNotes  func(map[string]string)

	notesChanged bool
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
		if _, ok := s.notes[key]; ok { // the session is gone: nobody is left to remind
			delete(s.notes, key)
			s.notesChanged = true
			s.flushNotes()
		}
		return
	}
	cur, ok := s.sessions[key]
	if !ok {
		cur = &Session{ID: e.SessionID, Host: e.Host, Started: s.now(), fresh: e.Hook == "SessionStart"}
		s.sessions[key] = cur
	}
	prev = cur.Status
	cur.seenAt = s.now()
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
	if e.Status != "" && e.Status != Error {
		cur.Exhausted, cur.Until = false, time.Time{}
	}
	switch e.Hook {
	case "StopFailure":
		cur.Exhausted = e.Error == "rate_limit"
		cur.Until = time.Time{}
		if cur.Exhausted {
			cur.Until = s.quotaUntil()
		}
		cur.Compacting = false
	case "PreCompact":
		cur.Compacting, cur.compactAt = true, s.now()
	case "PostCompact":
		if cur.Compacting {
			cur.Burps++
		}
		cur.Compacting = false
	case "SubagentStart":
		if e.AgentID != "" {
			if cur.agents == nil {
				cur.agents = map[string]time.Time{}
			}
			cur.agents[e.AgentID] = s.now()
		}
	case "SubagentStop":
		delete(cur.agents, e.AgentID)
	}
	switch e.Hook {
	case "UserPromptSubmit":
		cur.Turn, cur.Glasses, cur.Compacting, cur.Reminded = s.now(), false, false, ""
	case "Stop", "StopFailure":
		cur.Compacting, cur.agents = false, nil // the turn is over: no subagent is still running, even if its SubagentStop never came
		if cur.Turn.IsZero() {
			cur.Turn = cur.Started
		}
	}
	if e.Tool != "" {
		cur.Tool, cur.toolAt = e.Tool, s.now()
	}
	if e.Git != "" {
		cur.Cheers++
		cur.CheerKind = e.Git
	}
	switch e.Hook {
	case "UserPromptSubmit", "Stop", "StopFailure":
		cur.Tool = ""
	}
	if e.Hook == "Stop" { // the session finished: hand its note back, once
		if n := s.notes[key]; n != "" {
			cur.Reminded, cur.Note = n, ""
			cur.RemindSeq++
			delete(s.notes, key)
			s.notesChanged = true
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
	s.flushNotes()
	cur.Note = s.notes[key]
	return prev, *cur, cur.Status != prev, append([]func(Status, Session){}, s.subs...)
}

// flushNotes tells the persistence hook the notes changed. The caller holds the lock.
func (s *Store) flushNotes() {
	if !s.notesChanged {
		return
	}
	s.notesChanged = false
	if s.onNotes != nil {
		cp := make(map[string]string, len(s.notes))
		for k, v := range s.notes {
			cp[k] = v
		}
		s.onNotes(cp) // under the lock, so saves stay in order (it only writes a small file)
	}
}

// MaxNote is the longest note, in runes: it has to fit the two lines of a toast.
const MaxNote = 52

// SetNote sets (or, with empty text, clears) the note of a session that is known. The note comes back as a toast
// when the session finishes.
func (s *Store) SetNote(host, id, text string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := host + "/" + id
	if _, ok := s.sessions[key]; !ok {
		return false
	}
	if r := []rune(strings.TrimSpace(text)); len(r) > MaxNote {
		text = string(r[:MaxNote])
	}
	text = strings.TrimSpace(text)
	if s.notes == nil {
		s.notes = map[string]string{}
	}
	if text == "" {
		delete(s.notes, key)
	} else {
		s.notes[key] = text
	}
	s.notesChanged = true
	s.flushNotes()
	return true
}

// LoadNotes restores saved notes (before any session is seen) and registers fn, called with a copy of every change.
func (s *Store) LoadNotes(saved map[string]string, fn func(map[string]string)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.notes = map[string]string{}
	for k, v := range saved {
		if v != "" {
			s.notes[k] = v
		}
	}
	s.onNotes = fn
}

var priority = []Status{Need, Error, Working, Done}

// SetQuota records the rate-limit windows the status line reported. A window that is absent keeps its old value
// only until its own reset time, so a session on another plan or an older Claude Code cannot leave stale numbers.
func (s *Store) SetQuota(q Quota) {
	s.mu.Lock()
	defer s.mu.Unlock()
	q.At = s.now()
	s.quota = q
}

// quotaUntil is when a rate-limited session can work again, as far as the status line told us: the reset of the
// window that is used up, else the 5 hour window. Zero when unknown. The caller holds the lock.
func (s *Store) quotaUntil() time.Time {
	now := s.now()
	var best *Window
	for _, w := range []*Window{s.quota.FiveHour, s.quota.SevenDay} {
		if w == nil || !w.ResetsAt.After(now) {
			continue
		}
		if best == nil || w.Used > best.Used || (w.Used == best.Used && w.ResetsAt.After(best.ResetsAt)) {
			best = w
		}
	}
	if best == nil {
		return time.Time{}
	}
	return best.ResetsAt
}

// Snapshot returns a sorted copy of the sessions and the pet state.
func (s *Store) Snapshot() Snapshot {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	out := make([]Session, 0, len(s.sessions))
	for _, v := range s.sessions {
		if v.Exhausted && !v.Until.IsZero() && now.After(v.Until) { // the quota is back: the session is free to work again
			v.Exhausted, v.Until, v.Status, v.Since = false, time.Time{}, Idle, now
		}
		if v.Agent == "codex" && v.Status == Working && !v.seenAt.IsZero() && now.Sub(v.seenAt) > codexSilentMax {
			v.Status, v.Since = Idle, now
		}
		if v.Compacting && now.Sub(v.compactAt) > compactMax {
			v.Compacting = false
		}
		if v.Tool != "" && now.Sub(v.toolAt) > toolMax {
			v.Tool = ""
		}
		v.Note = s.notes[v.Host+"/"+v.ID]
		v.Subagents = v.Subagents[:0:0]
		for id, at := range v.agents {
			if now.Sub(at) > subagentMax {
				delete(v.agents, id)
				continue
			}
			v.Subagents = append(v.Subagents, id)
		}
		sort.Strings(v.Subagents)
		out = append(out, *v)
	}
	sort.Slice(out, func(i, j int) bool {
		if ri, rj := rank(out[i].Status), rank(out[j].Status); ri != rj {
			return ri < rj
		}
		return out[i].Host+out[i].Name+out[i].ID < out[j].Host+out[j].Name+out[j].ID
	})
	var q *Quota
	if f, w := s.quota.FiveHour, s.quota.SevenDay; (f != nil && f.ResetsAt.After(now)) || (w != nil && w.ResetsAt.After(now)) {
		c := Quota{At: s.quota.At}
		if f != nil && f.ResetsAt.After(now) {
			c.FiveHour = f
		}
		if w != nil && w.ResetsAt.After(now) {
			c.SevenDay = w
		}
		q = &c
	}
	snap := Snapshot{Top: "sleep", Sessions: out, LastActive: s.last, Today: s.today, Quota: q}
	for _, p := range priority {
		for _, v := range out {
			if v.Status == p {
				snap.Top = string(p)
				if p == Error { // only rate limits? then Mochi is exhausted rather than hurt
					snap.Exhausted = true
					for _, e := range out {
						if e.Status == Error && !e.Exhausted {
							snap.Exhausted = false
						}
					}
				}
				return snap
			}
		}
	}
	return snap
}

func rank(st Status) int {
	for i, p := range priority {
		if p == st {
			return i
		}
	}
	return len(priority)
}
