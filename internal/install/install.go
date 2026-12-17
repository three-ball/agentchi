// Package install adds and removes Agentchi's hooks in a Claude Code
// settings.json, without touching anything else in that file.
package install

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Marker is appended to every command Agentchi owns so it can find it again.
const Marker = "# agentchi"

// Events are the Claude Code hook events Agentchi listens to.
var Events = []string{"SessionStart", "UserPromptSubmit", "PostToolUse", "Notification", "PermissionRequest", "PreToolUse", "Stop", "SessionEnd"}

// CodexEvents are the Codex CLI hook events (Codex has no Notification, SessionEnd or StopFailure).
var CodexEvents = []string{"SessionStart", "UserPromptSubmit", "PreToolUse", "PermissionRequest", "PostToolUse", "Stop"}

// Agents lists the agent names accepted by `agentchi hooks --agent`.
const Agents = "claude|codex"

// EventsOf returns the hook events of an agent ("codex", anything else is Claude Code).
func EventsOf(agent string) []string {
	if agent == "codex" {
		return CodexEvents
	}
	return Events
}

// agentQuery tells the server which agent a hook belongs to; Claude Code is the default and needs nothing.
func agentQuery(agent string) string {
	if agent == "codex" {
		return "&agent=codex"
	}
	return ""
}

// PermissionTimeout is the hook timeout (seconds) written for PermissionRequest. That hook blocks while the dock waits
// for an answer, so it must outlast server.DefaultPermTimeout (110 s) and the curl limit below (125 s).
const PermissionTimeout = 130

// Command returns the shell command a hook runs. It never fails, so Claude
// Code keeps working when Agentchi is not running.
func Command(addr, agent string) string {
	return fmt.Sprintf(`curl -s -m 2 -X POST "http://%s/event?host=$(hostname)%s" --data-binary @- >/dev/null 2>&1 || true %s`, addr, agentQuery(agent), Marker)
}

// PermissionCommand returns the command for the PermissionRequest hook. It prints the dock's decision (JSON for
// Claude Code) and prints nothing when the dock is not running, unanswered or unreachable, so Claude Code then asks in
// its own prompt as before.
func PermissionCommand(addr, agent string) string {
	return fmt.Sprintf(`curl -s -m 125 -X POST "http://%s/permission?host=$(hostname)%s" --data-binary @- 2>/dev/null || true %s`, addr, agentQuery(agent), Marker)
}

// hookEntry is the hooks entry Agentchi adds for event ev.
func hookEntry(ev, addr, agent string) map[string]any {
	h := map[string]any{"type": "command", "command": Command(addr, agent)}
	e := map[string]any{"hooks": []any{h}}
	if agent == "codex" { // Codex has no AskUserQuestion; only PermissionRequest blocks for an answer
		e["matcher"] = ""
		if ev == "PermissionRequest" {
			h["command"] = PermissionCommand(addr, agent)
			h["timeout"] = PermissionTimeout
		}
		return e
	}
	if ev == "PermissionRequest" || ev == "PreToolUse" {
		h["command"] = PermissionCommand(addr, agent)
		h["timeout"] = PermissionTimeout
	}
	if ev == "PreToolUse" { // only questions: the dock answers AskUserQuestion; every other tool is untouched
		e["matcher"] = "AskUserQuestion"
	}
	return e
}

// DefaultSettingsPath is ~/.claude/settings.json, or ~/.codex/hooks.json for Codex.
func DefaultSettingsPath(agent string) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	if agent == "codex" {
		return filepath.Join(home, ".codex", "hooks.json"), nil
	}
	return filepath.Join(home, ".claude", "settings.json"), nil
}

func load(path string) (map[string]any, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return map[string]any{}, nil
	}
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(string(b)) == "" {
		return map[string]any{}, nil
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, fmt.Errorf("%s is not valid JSON: %w", path, err)
	}
	return m, nil
}

func save(path string, m map[string]any) error {
	b, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	// Keep one backup of the user's original file.
	if orig, err := os.ReadFile(path); err == nil {
		bak := path + ".agentchi.bak"
		if _, err := os.Stat(bak); errors.Is(err, os.ErrNotExist) {
			if err := os.WriteFile(bak, orig, 0o600); err != nil {
				return err
			}
		}
	}
	tmp := path + ".agentchi.tmp"
	if err := os.WriteFile(tmp, append(b, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func isOurs(entry any) bool {
	e, ok := entry.(map[string]any)
	if !ok {
		return false
	}
	hs, _ := e["hooks"].([]any)
	for _, h := range hs {
		if hm, ok := h.(map[string]any); ok {
			if c, _ := hm["command"].(string); strings.HasSuffix(strings.TrimSpace(c), Marker) {
				return true
			}
		}
	}
	return false
}

// Install adds the hooks for every event in Events. It returns the events it
// added; events that already had an Agentchi hook are left alone.
func Install(agent, path, addr string) (added []string, err error) {
	m, err := load(path)
	if err != nil {
		return nil, err
	}
	hooks, _ := m["hooks"].(map[string]any)
	if m["hooks"] != nil && hooks == nil {
		return nil, errors.New(`"hooks" in settings.json is not an object`)
	}
	if hooks == nil {
		hooks = map[string]any{}
	}
	for _, ev := range EventsOf(agent) {
		list, _ := hooks[ev].([]any)
		if hooks[ev] != nil && list == nil {
			return nil, fmt.Errorf(`hooks.%s is not a list`, ev)
		}
		has := false
		for _, e := range list {
			if isOurs(e) {
				has = true
			}
		}
		if has {
			continue
		}
		list = append(list, hookEntry(ev, addr, agent))
		hooks[ev] = list
		added = append(added, ev)
	}
	if len(added) == 0 {
		return nil, nil
	}
	m["hooks"] = hooks
	return added, save(path, m)
}

// Uninstall removes every hook Agentchi added and returns the affected events.
func Uninstall(path string) (removed []string, err error) {
	m, err := load(path)
	if err != nil {
		return nil, err
	}
	hooks, _ := m["hooks"].(map[string]any)
	for ev, v := range hooks {
		list, _ := v.([]any)
		var keep []any
		for _, e := range list {
			if !isOurs(e) {
				keep = append(keep, e)
			}
		}
		if len(keep) == len(list) {
			continue
		}
		removed = append(removed, ev)
		if len(keep) == 0 {
			delete(hooks, ev)
		} else {
			hooks[ev] = keep
		}
	}
	if len(removed) == 0 {
		return nil, nil
	}
	if len(hooks) == 0 {
		delete(m, "hooks")
	}
	sort.Strings(removed)
	return removed, save(path, m)
}

// Status lists the events that currently have an Agentchi hook.
func Status(agent, path string) ([]string, error) {
	m, err := load(path)
	if err != nil {
		return nil, err
	}
	hooks, _ := m["hooks"].(map[string]any)
	var on []string
	for _, ev := range EventsOf(agent) {
		list, _ := hooks[ev].([]any)
		for _, e := range list {
			if isOurs(e) {
				on = append(on, ev)
				break
			}
		}
	}
	return on, nil
}

// Missing returns the events of agent that are not in present.
func Missing(agent string, present []string) []string {
	have := map[string]bool{}
	for _, ev := range present {
		have[ev] = true
	}
	var out []string
	for _, ev := range EventsOf(agent) {
		if !have[ev] {
			out = append(out, ev)
		}
	}
	return out
}
