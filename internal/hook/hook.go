// Package hook turns Claude Code hook payloads into state events.
package hook

import (
	"bufio"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/three-ball/agentchi/internal/state"
)

// payload is the subset of the Claude Code hook JSON that Agentchi reads.
type payload struct {
	SessionID        string          `json:"session_id"`
	TranscriptPath   string          `json:"transcript_path"`
	CWD              string          `json:"cwd"`
	HookEventName    string          `json:"hook_event_name"`
	Message          string          `json:"message"`
	NotificationType string          `json:"notification_type"`
	LastMessage      string          `json:"last_assistant_message"`
	Error            string          `json:"error"` // StopFailure: rate_limit, server_error, ...
	TranscriptPath   string          `json:"transcript_path"`
	AgentID          string          `json:"agent_id"` // SubagentStart and SubagentStop (and every hook that fires inside a subagent)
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

func outputText(resp json.RawMessage) string {
	var text string
	if json.Unmarshal(resp, &text) != nil {
		text = string(resp)
	}
	return text
}

// OutputOutcome reads what a test command printed (the tool_response of a hook): "fail" when it shows a failure,
// "pass" when it shows a pass and no failure, "" when it is not clear (the sunglasses then stay as they are).
func OutputOutcome(resp json.RawMessage) string {
	text := outputText(resp)
	switch {
	case failOut.MatchString(text):
		return "fail"
	case passOut.MatchString(text):
		return "pass"
	}
	return ""
}

var gitCmd = regexp.MustCompile(`(^|[\s;&|(])git\s+(?:(?:-[Cc]|--git-dir|--work-tree)\s+\S+\s+|-\S+\s+)*(commit|push)(\s|$)`)

// GitAction reports "push" or "commit" when a shell command commits or pushes with git ("push" wins when it does
// both), and "" for anything else, a dry run included.
func GitAction(cmd string) string {
	if strings.Contains(cmd, "--dry-run") {
		return ""
	}
	act := ""
	for _, m := range gitCmd.FindAllStringSubmatch(cmd, -1) {
		if act != "push" {
			act = m[2]
		}
	}
	return act
}

var gitFailOut = regexp.MustCompile(`(?m)^(error|fatal):|\[rejected\]|nothing to commit|Everything up-to-date`)

// ToolKind sorts a tool by what the agent is doing with it, for the prop Mochi holds: "read" (reading files and
// searching code), "edit" (changing files), "run" (shell commands) or "search" (the web). Other tools give "".
func ToolKind(name string) string {
	switch name {
	case "Read", "Grep", "Glob", "NotebookRead", "LS", "read_file", "list_dir", "grep_files":
		return "read"
	case "Edit", "Write", "MultiEdit", "NotebookEdit", "apply_patch", "ApplyPatch":
		return "edit"
	case "Bash", "BashOutput", "KillShell", "shell", "exec_command", "local_shell":
		return "run"
	case "WebSearch", "WebFetch", "web_search":
		return "search"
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

// ErrIgnored means the payload is valid but must not show up in the panel (a helper session of the agent).
var ErrIgnored = errors.New("helper session, ignored")

// isHelperRollout reports whether the Codex rollout at path belongs to a helper the app started itself (the
// "guardian" that reviews approvals, other subagents): its first line says source {"subagent": ...}. Only a rollout
// on this machine can be read; any error (remote host, no path, other format) means "not a helper".
func isHelperRollout(path string) bool {
	if path == "" {
		return false
	}
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	line, err := bufio.NewReaderSize(f, 1<<16).ReadBytes('\n')
	if err != nil && len(line) == 0 {
		return false
	}
	var m struct {
		Payload struct {
			Source json.RawMessage `json:"source"`
		} `json:"payload"`
	}
	if json.Unmarshal(line, &m) != nil {
		return false
	}
	return strings.Contains(string(m.Payload.Source), `"subagent"`)
}

// Parse reads one hook payload of agent ("claude" or "codex"; both send the same fields for the events Agentchi uses).
func Parse(r io.Reader, host, agent string) (state.Event, error) {
	var p payload
	if err := json.NewDecoder(io.LimitReader(r, 1<<22)).Decode(&p); err != nil {
		return state.Event{}, err
	}
	if p.SessionID == "" {
		return state.Event{}, errors.New("missing session_id")
	}
	if agent == "codex" && p.HookEventName != "SessionEnd" && isHelperRollout(p.TranscriptPath) {
		return state.Event{}, ErrIgnored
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
	// A hook that cannot run python (Windows) posts the plain payload: read the transcript here when it is on this machine.
	if p.Usage == nil && p.HookEventName == "Stop" && p.TranscriptPath != "" && host == "local" {
		e.Usage = TranscriptUsage(p.TranscriptPath, agent)
	}
	switch p.HookEventName {
	case "SessionStart":
		e.Status = state.Idle
	case "UserPromptSubmit", "PreToolUse":
		e.Status = state.Working
	case "PostToolUse", "PostToolUseFailure":
		e.Status = state.Working
		e.Tool = ToolKind(p.ToolName)
		// PostToolUse only fires for a tool that went through (Codex also tells the output, so judge by it).
		if p.HookEventName == "PostToolUse" && p.ToolName == "Bash" || agent == "codex" && e.Tool == "run" {
			if g := GitAction(p.ToolInput.Command); g != "" {
				var out string
				if agent == "codex" {
					out = outputText(p.ToolResponse)
				}
				if !gitFailOut.MatchString(out) {
					e.Git = g
				}
			}
		}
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
		if p.NotificationType == "quota_auto_resume_fired" { // the quota is back and Claude carries on by itself
			e.Status = state.Working
		}
	case "Interrupt": // Codex: the user pressed Esc. No Stop follows, so the turn is over
		e.Status = state.Idle
	case "Stop":
		e.Status = state.Done
	case "StopFailure":
		e.Status = state.Error
		e.Error = p.Error
	case "PreCompact", "PostCompact": // no change of state: the pet only gets full, then burps
	case "SubagentStart", "SubagentStop": // a tiny Mochi pops up, then waves goodbye
		e.AgentID = p.AgentID
	case "SessionEnd":
		e.End = true
	default:
		return state.Event{}, errors.New("unsupported hook_event_name: " + p.HookEventName)
	}
	return e, nil
}

// ParseQuota reads the rate limits out of the JSON Claude Code feeds a status line (rate_limits.five_hour and
// rate_limits.seven_day: used_percentage 0 to 100 and resets_at in epoch seconds). ok is false when there are none,
// which is the case for API users and before the first response of a session.
func ParseQuota(r io.Reader) (q state.Quota, ok bool) {
	var p struct {
		RateLimits struct {
			FiveHour *rateWindow `json:"five_hour"`
			SevenDay *rateWindow `json:"seven_day"`
		} `json:"rate_limits"`
	}
	if json.NewDecoder(io.LimitReader(r, 1<<20)).Decode(&p) != nil {
		return q, false
	}
	q.FiveHour, q.SevenDay = p.RateLimits.FiveHour.window(), p.RateLimits.SevenDay.window()
	return q, q.FiveHour != nil || q.SevenDay != nil
}

type rateWindow struct {
	Used   *float64 `json:"used_percentage"`
	Resets *int64   `json:"resets_at"`
}

func (w *rateWindow) window() *state.Window {
	if w == nil || w.Used == nil || w.Resets == nil {
		return nil
	}
	return &state.Window{Used: *w.Used, ResetsAt: time.Unix(*w.Resets, 0)}
}
