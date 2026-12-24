// Package install adds and removes Agentchi's hooks in a Claude Code
// settings.json, without touching anything else in that file.
package install

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"sort"
	"strings"
)

// Marker is appended to every command Agentchi owns so it can find it again.
const Marker = "# agentchi"

// Events are the Claude Code hook events Agentchi listens to.
// StopFailure (rate limits), PreCompact / PostCompact and SubagentStart / SubagentStop drive the care features of v0.9.
var Events = []string{"SessionStart", "UserPromptSubmit", "PostToolUse", "PostToolUseFailure", "Notification", "PermissionRequest", "PreToolUse", "Stop", "StopFailure", "PreCompact", "PostCompact", "SubagentStart", "SubagentStop", "SessionEnd"}

// CodexEvents are the Codex CLI hook events (Codex has no Notification or StopFailure). Interrupt (Esc) and SessionEnd
// matter because neither is followed by a Stop: without them the session would stay Working for ever.
var CodexEvents = []string{"SessionStart", "UserPromptSubmit", "PreToolUse", "PermissionRequest", "PostToolUse", "Stop", "Interrupt", "SessionEnd"}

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
	if agent == "codex" {
		return fmt.Sprintf(`%sprintf '%%s' "$D" | curl -s -m 2 -X POST "http://%s/event?host=$(hostname)%s" --data-binary @- >/dev/null 2>&1 || true %s`, skipHelper, addr, agentQuery(agent), Marker)
	}
	return fmt.Sprintf(`curl -s -m 2 -X POST "http://%s/event?host=$(hostname)%s" --data-binary @- >/dev/null 2>&1 || true %s`, addr, agentQuery(agent), Marker)
}

// skipHelper starts every Codex hook command: it reads the payload into $D and stops quietly when the session's
// rollout (transcript_path) begins with a "subagent" source, such as the guardian that "Approve for me" starts for
// each approval. The check runs on the machine Codex runs on, so it also works on an SSH host. Mirrored in remote.py.
const skipHelper = `D=$(cat); F=$(printf '%s' "$D" | sed -n 's/.*"transcript_path" *: *"\([^"]*\)".*/\1/p'); head -n1 "$F" 2>/dev/null | grep -q '"subagent"' && exit 0; `

// PostToolCommand is the command of the Claude Code PostToolUse hook. Unlike Command it lets what the server answers
// reach Claude Code: the "real whip" replies with JSON (additionalContext); every other time the reply is empty.
// -f keeps an HTTP error page out of stdout.
func PostToolCommand(addr, agent string) string {
	return fmt.Sprintf(`curl -sf -m 2 -X POST "http://%s/event?host=$(hostname)%s" --data-binary @- 2>/dev/null || true %s`, addr, agentQuery(agent), Marker)
}

// PermissionCommand returns the command for the PermissionRequest hook. It prints the dock's decision (JSON for
// Claude Code) and prints nothing when the dock is not running, unanswered or unreachable, so Claude Code then asks in
// its own prompt as before.
func PermissionCommand(addr, agent string) string {
	return fmt.Sprintf(`curl -s -m 125 -X POST "http://%s/permission?host=$(hostname)%s" --data-binary @- 2>/dev/null || true %s`, addr, agentQuery(agent), Marker)
}

// usageScript runs inside the Stop hook command, as `python3 -c`: it reads the hook JSON on stdin, adds up the token
// usage of the transcript (one count per message id, the last one wins because the transcript repeats a message while
// it streams) and prints the JSON again with "agentchi_usage" added. Any failure prints nothing. It must not contain
// a single quote, and it is mirrored in remote.py.
const usageScript = `import sys,json
d=json.load(sys.stdin)
m={}
for l in open(d["transcript_path"]):
    try:
        o=json.loads(l)
        g=o["message"]
        u=g["usage"]
        if o.get("type")=="assistant" and not o.get("isSidechain"):
            m[g.get("id") or o.get("uuid")]=(g.get("model") or "",u)
    except Exception:
        pass
b={}
for k,u in m.values():
    r=b.setdefault(k,[0,0,0,0])
    for i,n in enumerate(("input_tokens","output_tokens","cache_read_input_tokens","cache_creation_input_tokens")):
        r[i]+=int(u.get(n) or 0)
d["agentchi_usage"]={"by_model":b}
print(json.dumps(d))`

// codexUsageScript is usageScript for a Codex rollout: the last token_count event holds the session's running total
// (input tokens include the cached ones, so those are split off) and the last turn_context names the model. It must
// not contain a single quote either, and it is mirrored in remote.py.
const codexUsageScript = `import sys,json
d=json.load(sys.stdin)
t={}
m=""
for l in open(d["transcript_path"]):
    try:
        o=json.loads(l)
        p=o["payload"]
        if o.get("type")=="turn_context" and p.get("model"):
            m=p["model"]
        elif o.get("type")=="event_msg" and p.get("type")=="token_count" and p.get("info"):
            t=p["info"]["total_token_usage"]
    except Exception:
        pass
if t:
    c=int(t.get("cached_input_tokens") or 0)
    d["agentchi_usage"]={"by_model":{m:[max(int(t.get("input_tokens") or 0)-c,0),int(t.get("output_tokens") or 0),c,0]}}
    print(json.dumps(d))`

// StopCommand is the command of the Stop hook: the same as Command, but the payload first passes through the usage
// script of the agent so Agentchi also learns the session's token usage, on this machine or on a remote one over SSH.
// Without python3, or when the script fails, the original payload is posted as it was.
func StopCommand(addr, agent string) string {
	script := usageScript
	if agent == "codex" {
		script = codexUsageScript
	}
	pre := "D=$(cat); "
	if agent == "codex" {
		pre = skipHelper
	}
	return fmt.Sprintf(`%sU=$(printf '%%s' "$D" | python3 -c '%s' 2>/dev/null); printf '%%s' "${U:-$D}" | curl -s -m 2 -X POST "http://%s/event?host=$(hostname)%s" --data-binary @- >/dev/null 2>&1 || true %s`, pre, script, addr, agentQuery(agent), Marker)
}

// Windows selects the hooks of the Windows port: no shell, curl, python3 or $(hostname) there. Claude gets
// type:"http" hooks (the server reads the transcript for tokens itself), Codex runs HookExe, a small relay. Tests flip it.
var Windows = runtime.GOOS == "windows"

// HookExe is the path of agentchi-hook.exe, the relay Codex hooks run on Windows. main sets it (next to agentchi.exe).
var HookExe = "agentchi-hook.exe"

// httpMarker is in the URL of every http hook Agentchi owns, hookMarker in every command that runs the relay.
const (
	httpMarker = "via=agentchi"
	hookMarker = "agentchi-hook"
)

// shellWord writes the relay's path for a Codex hook command. Codex runs it through the session's shell, PowerShell by
// default on Windows and cmd.exe otherwise. A quoted path is a syntax error in PowerShell (it is read as a string, not
// run), so the path goes bare, which both accept; main shortens folders with spaces first. A path that still has a
// space gets PowerShell's call operator.
func shellWord(path string) string {
	if !strings.ContainsAny(path, " &()'") {
		return path
	}
	return `& "` + path + `"`
}

// windowsEntry is hookEntry for Windows. The http hook answers like a command hook would: the permission reply and the
// whip's additionalContext travel in the response body.
func windowsEntry(ev, addr, agent string) map[string]any {
	blocking := ev == "PermissionRequest" || (agent != "codex" && ev == "PreToolUse")
	var h map[string]any
	if agent == "codex" {
		kind := "event"
		if blocking {
			kind = "permission"
		}
		cmd := fmt.Sprintf(`%s %s --agent codex --addr %s`, shellWord(HookExe), kind, addr)
		h = map[string]any{"type": "command", "command": cmd, "commandWindows": cmd}
	} else {
		path := "/event"
		if blocking {
			path = "/permission"
		}
		h = map[string]any{"type": "http", "url": fmt.Sprintf("http://%s%s?%s", addr, path, httpMarker)}
	}
	if blocking {
		h["timeout"] = PermissionTimeout
	}
	e := map[string]any{"hooks": []any{h}}
	if agent == "codex" {
		e["matcher"] = ""
	} else if ev == "PreToolUse" {
		e["matcher"] = "AskUserQuestion"
	}
	return e
}

// hookEntry is the hooks entry Agentchi adds for event ev.
func hookEntry(ev, addr, agent string) map[string]any {
	if Windows {
		return windowsEntry(ev, addr, agent)
	}
	h := map[string]any{"type": "command", "command": Command(addr, agent)}
	e := map[string]any{"hooks": []any{h}}
	if agent == "codex" { // Codex has no AskUserQuestion; only PermissionRequest blocks for an answer
		e["matcher"] = ""
		if ev == "Stop" {
			h["command"] = StopCommand(addr, agent)
		}
		if ev == "PermissionRequest" {
			h["command"] = PermissionCommand(addr, agent)
			h["timeout"] = PermissionTimeout
		}
		return e
	}
	if ev == "Stop" {
		h["command"] = StopCommand(addr, agent)
	}
	if ev == "PostToolUse" {
		h["command"] = PostToolCommand(addr, agent)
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
			if c, _ := hm["command"].(string); strings.HasSuffix(strings.TrimSpace(c), Marker) || strings.Contains(c, hookMarker) {
				return true
			}
			if u, _ := hm["url"].(string); strings.Contains(u, httpMarker) {
				return true
			}
		}
	}
	return false
}

// Install adds the hooks for every event in Events. It returns the events it
// added or brought up to date; events whose Agentchi hook is already current are left alone.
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
		want := hookEntry(ev, addr, agent)
		has, stale := false, false
		for i, e := range list {
			if isOurs(e) {
				has = true
				if !reflect.DeepEqual(normalize(e), normalize(want)) { // an older version's command: replace it in place
					list[i], stale = want, true
				}
			}
		}
		if has && !stale {
			continue
		}
		if !has {
			list = append(list, want)
		}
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

// normalize makes an entry comparable with the one hookEntry builds (numbers read from JSON are float64).
func normalize(e any) any {
	b, _ := json.Marshal(e)
	var out any
	_ = json.Unmarshal(b, &out)
	return out
}

// StatusMarker ends the status line command Agentchi writes. The command also carries the user's own status line
// (base64 in B), which it keeps running, so Uninstall can put it back.
const StatusMarker = "# agentchi-statusline"

var statusOrig = regexp.MustCompile(`^B='([A-Za-z0-9+/=]*)';`)

// StatuslineCommand wraps orig (the user's status line command, may be empty): it posts the JSON Claude Code feeds a
// status line to Agentchi's /quota (in the background, never delaying the line) and then runs orig on the same JSON.
func StatuslineCommand(addr, orig string) string {
	cmd := fmt.Sprintf(`B='%s'; D=$(cat); printf '%%s' "$D" | curl -s -m 1 -X POST "http://%s/quota?host=$(hostname)" --data-binary @- >/dev/null 2>&1 &`,
		base64.StdEncoding.EncodeToString([]byte(orig)), addr)
	if orig != "" {
		cmd += ` printf '%s' "$D" | eval "$(printf %s "$B" | base64 -d)"`
	}
	return cmd + " " + StatusMarker
}

func statusIsOurs(cmd string) bool { return strings.HasSuffix(strings.TrimSpace(cmd), StatusMarker) }

func statusOrigOf(cmd string) string {
	m := statusOrig.FindStringSubmatch(cmd)
	if m == nil {
		return ""
	}
	b, _ := base64.StdEncoding.DecodeString(m[1])
	return string(b)
}

// InstallStatusline makes Claude Code's status line report the rate limits to Agentchi, keeping the user's own
// status line (its command, padding, ...) working. It returns false when it is already so.
func InstallStatusline(path, addr string) (bool, error) {
	m, err := load(path)
	if err != nil {
		return false, err
	}
	sl, _ := m["statusLine"].(map[string]any)
	if m["statusLine"] != nil && sl == nil {
		return false, errors.New(`"statusLine" in settings.json is not an object`)
	}
	if sl == nil {
		sl = map[string]any{}
	}
	cmd, _ := sl["command"].(string)
	if t, _ := sl["type"].(string); t != "" && t != "command" {
		return false, fmt.Errorf("statusLine type %q is not supported", t)
	}
	orig := cmd
	if statusIsOurs(cmd) {
		orig = statusOrigOf(cmd)
	}
	want := StatuslineCommand(addr, orig)
	if cmd == want && sl["type"] == "command" {
		return false, nil
	}
	sl["type"], sl["command"] = "command", want
	m["statusLine"] = sl
	return true, save(path, m)
}

// UninstallStatusline puts the user's own status line back (or removes it when there was none).
func UninstallStatusline(path string) (bool, error) {
	m, err := load(path)
	if err != nil {
		return false, err
	}
	sl, _ := m["statusLine"].(map[string]any)
	cmd, _ := sl["command"].(string)
	if sl == nil || !statusIsOurs(cmd) {
		return false, nil
	}
	if orig := statusOrigOf(cmd); orig != "" {
		sl["command"] = orig
	} else {
		delete(m, "statusLine")
	}
	return true, save(path, m)
}

// StatuslineStatus reports whether the status line reports to Agentchi.
func StatuslineStatus(path string) (bool, error) {
	m, err := load(path)
	if err != nil {
		return false, err
	}
	sl, _ := m["statusLine"].(map[string]any)
	cmd, _ := sl["command"].(string)
	return statusIsOurs(cmd), nil
}
