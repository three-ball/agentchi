// Package perm holds the permission requests that Claude Code's PermissionRequest
// hook is waiting on, until the user answers them in the dock.
package perm

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
)

// Suggestion is one of the "always allow ..." style options Claude Code offers with a request
// (permission_suggestions). Raw is sent back untouched as updatedPermissions when the user picks it.
type Suggestion struct {
	Type     string          `json:"type"`
	Text     string          `json:"text"`
	Behavior string          `json:"behavior,omitempty"`
	Raw      json.RawMessage `json:"-"`
}

// Option is one choice of a question Claude asks (AskUserQuestion).
type Option struct {
	Label       string `json:"label"`
	Description string `json:"description,omitempty"`
}

// Question is one question of an AskUserQuestion call. The answer is an option label, several joined by ", "
// (Multi), or any free text.
type Question struct {
	Question string   `json:"question"`
	Header   string   `json:"header,omitempty"`
	Options  []Option `json:"options"`
	Multi    bool     `json:"multi"`
}

// Request is one pending permission prompt, or (Kind "question") one AskUserQuestion call, or (Kind "reply") the
// quick replies offered when an agent stops.
type Request struct {
	Kind        string          `json:"kind"`              // "permission", "question" or "reply"
	Replies     []string        `json:"replies,omitempty"` // labels of the buttons of a reply card
	ReplyTexts  []string        `json:"-"`                 // what each button sends to the agent, same order as Replies
	Until       time.Time       `json:"until,omitempty"`   // a reply card waits until then
	Questions   []Question      `json:"questions,omitempty"`
	Agent       string          `json:"agent"` // "claude" or "codex"
	Hook        string          `json:"-"`     // the hook event that asked: PermissionRequest or PreToolUse
	Input       json.RawMessage `json:"-"`     // the tool_input, returned with the answers added
	ID          string          `json:"id"`
	Host        string          `json:"host"`
	SessionID   string          `json:"session"`
	Name        string          `json:"name"`
	Tool        string          `json:"tool"`
	Summary     string          `json:"summary"`
	Detail      string          `json:"detail"`
	Suggestions []Suggestion    `json:"suggest"`
	Since       time.Time       `json:"since"`
}

// Decision is the user's answer.
type Decision struct {
	Allow      bool
	Suggestion *Suggestion       // set when the user picked one of the suggestions (always an allow)
	Answers    map[string]string // question text -> answer, for a question
	Skip       bool              // "answer in the terminal": no decision
	Text       string            // the reply text picked on a reply card
}

// Outcome says how Wait ended.
type Outcome int

const (
	Decided   Outcome = iota // the user answered
	TimedOut                 // nobody answered in time: let Claude Code ask in the terminal
	Cancelled                // the hook went away or the session moved on: the terminal answered
)

// ErrUnknown means the request is gone already (answered elsewhere, timed out or cancelled).
var ErrUnknown = errors.New("no such pending request")

type entry struct {
	req Request
	ch  chan Decision
	off chan struct{} // closed on cancel
}

// Broker tracks pending requests. The zero value is not usable; call New.
type Broker struct {
	mu   sync.Mutex
	seq  int
	pend map[string]*entry
	now  func() time.Time
}

// New returns an empty broker.
func New() *Broker { return &Broker{pend: map[string]*entry{}, now: time.Now} }

// Wait registers r and blocks until the user decides, timeout passes or done is closed.
func (b *Broker) Wait(r Request, timeout time.Duration, done <-chan struct{}) (Decision, Outcome) {
	b.mu.Lock()
	b.seq++
	r.ID = fmt.Sprintf("p%d", b.seq)
	r.Since = b.now()
	if r.Kind == "reply" {
		r.Until = r.Since.Add(timeout)
	}
	e := &entry{req: r, ch: make(chan Decision, 1), off: make(chan struct{})}
	b.pend[r.ID] = e
	b.mu.Unlock()
	defer func() { b.mu.Lock(); delete(b.pend, r.ID); b.mu.Unlock() }()

	t := time.NewTimer(timeout)
	defer t.Stop()
	select {
	case d := <-e.ch:
		return d, Decided
	case <-t.C:
		return Decision{}, TimedOut
	case <-e.off:
		return Decision{}, Cancelled
	case <-done:
		return Decision{}, Cancelled
	}
}

// Decide answers request id with choice: "allow", "deny" or "s<N>" (the N-th suggestion).
func (b *Broker) Decide(id, choice string) error {
	b.mu.Lock()
	e := b.pend[id]
	b.mu.Unlock()
	if e == nil {
		return ErrUnknown
	}
	var d Decision
	switch {
	case choice == "allow":
		d.Allow = true
	case choice == "deny":
	case choice == "skip":
		d.Skip = true
	case strings.HasPrefix(choice, "r"):
		var n int
		if _, err := fmt.Sscanf(choice[1:], "%d", &n); err != nil || e.req.Kind != "reply" || n < 0 || n >= len(e.req.ReplyTexts) {
			return errors.New("unknown reply")
		}
		d = Decision{Allow: true, Text: e.req.ReplyTexts[n]}
	case strings.HasPrefix(choice, "s"):
		var n int
		if _, err := fmt.Sscanf(choice[1:], "%d", &n); err != nil || n < 0 || n >= len(e.req.Suggestions) {
			return errors.New("unknown suggestion")
		}
		s := e.req.Suggestions[n]
		d = Decision{Allow: true, Suggestion: &s}
	default:
		return errors.New("unknown choice")
	}
	select {
	case e.ch <- d:
		return nil
	default:
		return ErrUnknown // already answered
	}
}

// Answer answers a question request: one non-empty answer for every question.
func (b *Broker) Answer(id string, answers map[string]string) error {
	b.mu.Lock()
	e := b.pend[id]
	b.mu.Unlock()
	if e == nil {
		return ErrUnknown
	}
	if e.req.Kind != "question" {
		return errors.New("not a question")
	}
	out := map[string]string{}
	for _, q := range e.req.Questions {
		a := strings.TrimSpace(answers[q.Question])
		if a == "" {
			return errors.New("missing answer to: " + q.Question)
		}
		out[q.Question] = a
	}
	select {
	case e.ch <- Decision{Allow: true, Answers: out}:
		return nil
	default:
		return ErrUnknown
	}
}

// List returns the pending requests, oldest first.
func (b *Broker) List() []Request {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := make([]Request, 0, len(b.pend))
	for _, e := range b.pend {
		out = append(out, e.req)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Since.Before(out[j].Since) || (out[i].Since.Equal(out[j].Since) && out[i].ID < out[j].ID)
	})
	return out
}

// CancelSession drops every pending request of a session (the terminal answered, or the session ended).
func (b *Broker) CancelSession(host, sessionID string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, e := range b.pend {
		if e.req.Host == host && e.req.SessionID == sessionID {
			select {
			case <-e.off:
			default:
				close(e.off)
			}
		}
	}
}

// Reply is what the hook that asked r prints for Claude Code. Answers go back as updatedInput (the original
// tool_input plus "answers"), through PermissionRequest or PreToolUse, whichever asked.
func Reply(r Request, d Decision) []byte {
	if r.Agent == "codex" { // Codex takes only a bare allow, or a deny with a message
		dec := map[string]any{"behavior": "deny", "message": "Denied from Agentchi"}
		if d.Allow {
			dec = map[string]any{"behavior": "allow"}
		}
		b, _ := json.Marshal(map[string]any{"hookSpecificOutput": map[string]any{"hookEventName": "PermissionRequest", "decision": dec}})
		return b
	}
	if d.Answers == nil {
		return Output(d)
	}
	in := map[string]json.RawMessage{}
	_ = json.Unmarshal(r.Input, &in)
	in["answers"], _ = json.Marshal(d.Answers)
	if r.Hook == "PreToolUse" {
		b, _ := json.Marshal(map[string]any{"hookSpecificOutput": map[string]any{
			"hookEventName": "PreToolUse", "permissionDecision": "allow", "updatedInput": in}})
		return b
	}
	b, _ := json.Marshal(map[string]any{"hookSpecificOutput": map[string]any{
		"hookEventName": "PermissionRequest",
		"decision":      map[string]any{"behavior": "allow", "updatedInput": in}}})
	return b
}

// Output is the JSON a PermissionRequest hook prints for Claude Code.
func Output(d Decision) []byte {
	dec := map[string]any{}
	if d.Allow {
		dec["behavior"] = "allow"
		if d.Suggestion != nil && len(d.Suggestion.Raw) > 0 {
			dec["updatedPermissions"] = []json.RawMessage{d.Suggestion.Raw}
		}
	} else {
		dec["behavior"] = "deny"
		dec["message"] = "Denied from Agentchi"
		dec["interrupt"] = false
	}
	b, _ := json.Marshal(map[string]any{"hookSpecificOutput": map[string]any{
		"hookEventName": "PermissionRequest",
		"decision":      dec,
	}})
	return b
}

// ReplyPrefix goes in front of a tapped reply, so the agent knows where the words came from.
const ReplyPrefix = "The user replied from Agentchi: "

// StopReply is what the Stop hook prints for the reply the user tapped: decision "block" with the text as the reason
// makes both Claude Code and Codex carry on with it as their next instruction.
func StopReply(text string) []byte {
	b, _ := json.Marshal(map[string]any{"decision": "block", "reason": ReplyPrefix + text})
	return b
}
