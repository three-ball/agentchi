// Package hook turns Claude Code hook payloads into state events.
package hook

import (
	"encoding/json"
	"errors"
	"io"
	"path/filepath"
	"regexp"

	"github.com/three-ball/agentchi/internal/state"
)

// payload is the subset of the Claude Code hook JSON that Agentchi reads.
type payload struct {
	SessionID        string          `json:"session_id"`
	CWD              string          `json:"cwd"`
	HookEventName    string          `json:"hook_event_name"`
	Message          string          `json:"message"`
	NotificationType string          `json:"notification_type"`
	LastMessage      string          `json:"last_assistant_message"`
	ToolName         string          `json:"tool_name"`
	ToolResponse     json.RawMessage `json:"tool_response"`
	ToolInput        struct {
		Command string `json:"command"`
	} `json:"tool_input"`
	// Usage is added by the Stop hook command (install.StopCommand) from the transcript on the machine the agent runs on.
	Usage *struct {
		ByModel map[string][4]int64 `json:"by_model"` // model -> input, output, cache read, cache write tokens
	} `json:"agentchi_usage"`
}

var testCmd = regexp.MustCompile(`(?i)(^|[\s;&|(])(` +
	`go\s+test|cargo\s+(test|nextest)|pytest|py\.test|python3?\s+-m\s+(pytest|unittest)|tox|nox|` +
	`(npm|pnpm|yarn|bun)(\s+run)?\s+(test|t|test:\S+)|npx\s+(jest|vitest|mocha|playwright\s+test)|jest|vitest|mocha|` +
	`make\s+(test|check)\S*|ctest|(mvn|\./mvnw|gradle|\./gradlew)(\s+-\S+)*\s+\S*test\S*|dotnet\s+test|rspec|bundle\s+exec\s+rspec|` +
	`rake\s+test|phpunit|\./vendor/bin/phpunit|swift\s+test|flutter\s+test|deno\s+test|mix\s+test|zig\s+(build\s+)?test` +
	`)(\s|$)`)

// IsTestCommand reports whether a shell command runs a test suite (go test, pytest, npm test, cargo test, ...).
func IsTestCommand(cmd string) bool { return testCmd.MatchString(cmd) }

var (
	// Codex tells a hook the output of a command but not its exit code, so a test run is judged by what it printed.
	failOut = regexp.MustCompile(`(^|\s)(FAIL|FAILED|FAILURES?|ERRORS?|panic:|Traceback)\b|--- FAIL|npm ERR!|\b[1-9][0-9]* (failed|failures?|errors?)\b`)
	passOut = regexp.MustCompile(`(?m)^ok\s|\bPASS\b|\bpassed\b|test result: ok|\b0 failed\b|All tests passed`)
)

// OutputOutcome reads what a test command printed (the tool_response of a hook): "fail" when it shows a failure,
// "pass" when it shows a pass and no failure, "" when it is not clear (the sunglasses then stay as they are).
func OutputOutcome(resp json.RawMessage) string {
	var text string
	if json.Unmarshal(resp, &text) != nil {
		text = string(resp)
	}
	switch {
	case failOut.MatchString(text):
		return "fail"
	case passOut.MatchString(text):
		return "pass"
	}
	return ""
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
	if err := json.NewDecoder(io.LimitReader(r, 1<<22)).Decode(&p); err != nil {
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
	if p.Usage != nil {
		e.Usage = map[string]state.Usage{}
		for model, v := range p.Usage.ByModel {
			e.Usage[model] = state.Usage{In: v[0], Out: v[1], CacheRead: v[2], CacheWrite: v[3]}
		}
	}
	switch p.HookEventName {
	case "SessionStart":
		e.Status = state.Idle
	case "UserPromptSubmit", "PreToolUse":
		e.Status = state.Working
	case "PostToolUse", "PostToolUseFailure":
		e.Status = state.Working
		// PostToolUse only fires for a tool that succeeded, PostToolUseFailure for one that failed.
		if p.ToolName == "Bash" && IsTestCommand(p.ToolInput.Command) {
			if agent == "codex" { // no PostToolUseFailure and no exit code: judge by the output
				e.Test = OutputOutcome(p.ToolResponse)
			} else {
				e.Test = "pass"
				if p.HookEventName == "PostToolUseFailure" {
					e.Test = "fail"
				}
			}
		}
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
