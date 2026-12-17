// Package hook turns Claude Code hook payloads into state events.
package hook

import (
	"encoding/json"
	"errors"
	"io"
	"path/filepath"

	"github.com/three-ball/agentchi/internal/state"
)

// payload is the subset of the Claude Code hook JSON that Agentchi reads.
type payload struct {
	SessionID        string `json:"session_id"`
	CWD              string `json:"cwd"`
	HookEventName    string `json:"hook_event_name"`
	Message          string `json:"message"`
	NotificationType string `json:"notification_type"`
	LastMessage      string `json:"last_assistant_message"`
}

// maxLast caps the stored last message (runes); the panel shows a scrollable excerpt.
const maxLast = 2000

func clip(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n-1]) + "…"
	}
	return s
}

// ParseClaude reads one Claude Code hook payload. host is the machine the
// hook ran on (the hook cannot know it, the caller passes it in).
func ParseClaude(r io.Reader, host string) (state.Event, error) { return Parse(r, host, "claude") }

// Parse reads one hook payload of agent ("claude" or "codex"; both send the same fields for the events Agentchi uses).
func Parse(r io.Reader, host, agent string) (state.Event, error) {
	var p payload
	if err := json.NewDecoder(io.LimitReader(r, 1<<16)).Decode(&p); err != nil {
		return state.Event{}, err
	}
	if p.SessionID == "" {
		return state.Event{}, errors.New("missing session_id")
	}
	e := state.Event{
		SessionID: p.SessionID,
		Host:      host,
		Agent:     agent,
		CWD:       p.CWD,
		Message:   p.Message,
		Hook:      p.HookEventName,
		Last:      clip(p.LastMessage, maxLast),
	}
	if p.CWD != "" {
		e.Name = filepath.Base(p.CWD)
	}
	switch p.HookEventName {
	case "SessionStart":
		e.Status = state.Idle
	case "UserPromptSubmit", "PreToolUse", "PostToolUse":
		e.Status = state.Working
	case "Notification", "PermissionRequest":
		e.Status = state.Need
	case "Stop":
		e.Status = state.Done
	case "StopFailure":
		e.Status = state.Error
	case "SessionEnd":
		e.End = true
	default:
		return state.Event{}, errors.New("unsupported hook_event_name: " + p.HookEventName)
	}
	return e, nil
}
