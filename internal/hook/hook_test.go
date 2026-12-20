package hook

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/three-ball/agentchi/internal/state"
)

func TestParseClaude(t *testing.T) {
	cases := []struct {
		event string
		want  state.Status
		end   bool
	}{
		{"SessionStart", state.Idle, false},
		{"UserPromptSubmit", state.Working, false},
		{"Notification", state.Need, false},
		{"PermissionRequest", state.Need, false},
		{"Stop", state.Done, false},
		{"StopFailure", state.Error, false},
		{"SessionEnd", "", true},
	}
	for _, c := range cases {
		body := `{"session_id":"s1","cwd":"/work/blog-api","hook_event_name":"` + c.event + `"}`
		e, err := ParseClaude(strings.NewReader(body), "vps")
		if err != nil {
			t.Fatalf("%s: %v", c.event, err)
		}
		if e.Status != c.want || e.End != c.end || e.Name != "blog-api" || e.Host != "vps" {
			t.Errorf("%s: got %+v", c.event, e)
		}
	}
}

func TestParseClaudeErrors(t *testing.T) {
	for _, body := range []string{``, `{}`, `{"session_id":"s","hook_event_name":"Nope"}`} {
		if _, err := ParseClaude(strings.NewReader(body), "h"); err == nil {
			t.Errorf("body %q: expected error", body)
		}
	}
}

func TestParseLastMessage(t *testing.T) {
	e, err := ParseClaude(strings.NewReader(`{"session_id":"s","hook_event_name":"Stop","last_assistant_message":"All tests pass."}`), "h")
	if err != nil || e.Last != "All tests pass." || e.Hook != "Stop" {
		t.Fatalf("got %+v err=%v", e, err)
	}
	long := strings.Repeat("é", 5000)
	e, _ = ParseClaude(strings.NewReader(`{"session_id":"s","hook_event_name":"Stop","last_assistant_message":"`+long+`"}`), "h")
	if n := len([]rune(e.Last)); n != maxLast {
		t.Fatalf("clipped to %d runes, want %d", n, maxLast)
	}
}

func TestParseCodex(t *testing.T) {
	e, err := Parse(strings.NewReader(`{"session_id":"c1","cwd":"/w/api","hook_event_name":"Stop","model":"gpt-5","turn_id":"t","last_assistant_message":"Fixed it."}`), "h", "codex")
	if err != nil || e.Agent != "codex" || e.Status != state.Done || e.Last != "Fixed it." {
		t.Fatalf("%+v %v", e, err)
	}
	for ev, want := range map[string]state.Status{"UserPromptSubmit": state.Working, "PreToolUse": state.Working, "PermissionRequest": state.Need} {
		e, err := Parse(strings.NewReader(`{"session_id":"c1","hook_event_name":"`+ev+`","tool_name":"Bash"}`), "h", "codex")
		if err != nil || e.Status != want {
			t.Fatalf("%s: %+v %v", ev, e, err)
		}
	}
}

func TestIsTestCommand(t *testing.T) {
	yes := []string{"go test ./...", "go test -tags gtk3 ./... 2>&1 | tail", "cd x && pytest -q", "npm test", "npm run test:unit", "pnpm test", "yarn test",
		"cargo test --all", "make test", "python -m pytest", "npx jest", "mvn -q test", "./gradlew test", "dotnet test", "FOO=1 vitest run"}
	no := []string{"go build ./...", "ls tests/", "git commit -m 'go test fixed'", "cat test.txt", "npm install", "echo contest", "make build"}
	for _, c := range yes {
		if !IsTestCommand(c) {
			t.Errorf("%q should be a test command", c)
		}
	}
	for _, c := range no {
		if IsTestCommand(c) {
			t.Errorf("%q should not be a test command", c)
		}
	}
}

func TestParseTestResult(t *testing.T) {
	ok := `{"session_id":"s","hook_event_name":"PostToolUse","tool_name":"Bash","tool_input":{"command":"go test ./..."}}`
	bad := `{"session_id":"s","hook_event_name":"PostToolUseFailure","tool_name":"Bash","tool_input":{"command":"go test ./..."}}`
	other := `{"session_id":"s","hook_event_name":"PostToolUse","tool_name":"Edit","tool_input":{"command":"go test"}}`
	for body, want := range map[string]string{ok: "pass", bad: "fail", other: ""} {
		e, err := ParseClaude(strings.NewReader(body), "h")
		if err != nil || e.Test != want || e.Status != state.Working {
			t.Fatalf("%s: %+v %v", body, e, err)
		}
	}
}

func TestParseUsage(t *testing.T) {
	e, err := ParseClaude(strings.NewReader(`{"session_id":"s","hook_event_name":"Stop","agentchi_usage":{"by_model":{"claude-opus-5-5":[10,20,30,40]}}}`), "h")
	u := e.Usage["claude-opus-5-5"]
	if err != nil || u.In != 10 || u.Out != 20 || u.CacheRead != 30 || u.CacheWrite != 40 {
		t.Fatalf("%+v %v", e.Usage, err)
	}
}

func TestCodexTestOutcome(t *testing.T) {
	cases := []struct{ out, want string }{
		{"ok  \tgithub.com/x/y\t0.012s", "pass"},
		{"--- FAIL: TestA (0.00s)\nFAIL\tgithub.com/x/y\t0.01s", "fail"},
		{"===== 3 passed in 0.5s =====", "pass"},
		{"===== 1 failed, 3 passed in 0.5s =====", "fail"},
		{"test result: ok. 5 passed; 0 failed; 0 ignored", "pass"},
		{"Tests:       2 failed, 5 passed, 7 total", "fail"},
		{"npm ERR! Test failed", "fail"},
		{"building...", ""},
	}
	for _, c := range cases {
		body := `{"session_id":"c","hook_event_name":"PostToolUse","tool_name":"Bash","tool_input":{"command":"go test ./..."},"tool_response":` + mustJSON(c.out) + `}`
		e, err := Parse(strings.NewReader(body), "h", "codex")
		if err != nil || e.Test != c.want {
			t.Errorf("%q: test=%q want %q (%v)", c.out, e.Test, c.want, err)
		}
	}
	// Not a test command: nothing to judge.
	e, _ := Parse(strings.NewReader(`{"session_id":"c","hook_event_name":"PostToolUse","tool_name":"Bash","tool_input":{"command":"ls"},"tool_response":"ok"}`), "h", "codex")
	if e.Test != "" {
		t.Fatalf("ls judged as a test: %q", e.Test)
	}
}

func mustJSON(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

func TestParseCareEvents(t *testing.T) {
	e, _ := ParseClaude(strings.NewReader(`{"session_id":"s","hook_event_name":"StopFailure","error":"rate_limit","last_assistant_message":"API Error: Rate limit reached"}`), "h")
	if e.Status != state.Error || e.Error != "rate_limit" {
		t.Fatalf("%+v", e)
	}
	e, _ = ParseClaude(strings.NewReader(`{"session_id":"s","hook_event_name":"SubagentStart","agent_id":"a1","agent_type":"Explore"}`), "h")
	if e.Status != "" || e.AgentID != "a1" || e.Hook != "SubagentStart" {
		t.Fatalf("%+v", e)
	}
	for _, ev := range []string{"PreCompact", "PostCompact", "SubagentStop"} {
		if e, err := ParseClaude(strings.NewReader(`{"session_id":"s","hook_event_name":"`+ev+`","trigger":"auto"}`), "h"); err != nil || e.Status != "" || e.Hook != ev {
			t.Fatalf("%s %+v %v", ev, e, err)
		}
	}
	e, _ = ParseClaude(strings.NewReader(`{"session_id":"s","hook_event_name":"Notification","notification_type":"quota_auto_resume_fired"}`), "h")
	if e.Status != state.Working {
		t.Fatalf("%+v", e)
	}
}

func TestParseQuota(t *testing.T) {
	q, ok := ParseQuota(strings.NewReader(`{"model":{},"rate_limits":{"five_hour":{"used_percentage":23.5,"resets_at":1738425600},"seven_day":{"used_percentage":41.2}}}`))
	if !ok || q.FiveHour == nil || q.FiveHour.Used != 23.5 || q.FiveHour.ResetsAt.Unix() != 1738425600 || q.SevenDay != nil {
		t.Fatalf("%+v %v", q, ok)
	}
	if _, ok := ParseQuota(strings.NewReader(`{"model":{}}`)); ok {
		t.Fatal("no limits is not ok")
	}
	if _, ok := ParseQuota(strings.NewReader(`nonsense`)); ok {
		t.Fatal("garbage is not ok")
	}
}

func TestTranscriptUsage(t *testing.T) {
	dir := t.TempDir()
	cl := filepath.Join(dir, "c.jsonl")
	os.WriteFile(cl, []byte(`{"type":"assistant","message":{"id":"m1","model":"opus","usage":{"input_tokens":1,"output_tokens":2}}}
{"type":"assistant","message":{"id":"m1","model":"opus","usage":{"input_tokens":10,"output_tokens":20,"cache_read_input_tokens":5}}}
{"type":"assistant","isSidechain":true,"message":{"id":"m2","model":"opus","usage":{"input_tokens":99}}}
{"type":"user"}
not json
{"type":"assistant","message":{"id":"m3","model":"opus","usage":{"input_tokens":1,"output_tokens":1,"cache_creation_input_tokens":7}}}
`), 0o644)
	got := TranscriptUsage(cl, "claude")["opus"]
	if want := (state.Usage{In: 11, Out: 21, CacheRead: 5, CacheWrite: 7}); got != want {
		t.Errorf("claude usage = %+v, want %+v", got, want)
	}
	cx := filepath.Join(dir, "x.jsonl")
	os.WriteFile(cx, []byte(`{"type":"turn_context","payload":{"model":"gpt-5"}}
{"type":"event_msg","payload":{"type":"token_count","info":{"total_token_usage":{"input_tokens":100,"cached_input_tokens":40,"output_tokens":9}}}}
`), 0o644)
	if got := TranscriptUsage(cx, "codex")["gpt-5"]; got != (state.Usage{In: 60, Out: 9, CacheRead: 40}) {
		t.Errorf("codex usage = %+v", got)
	}
	if TranscriptUsage(filepath.Join(dir, "none"), "claude") != nil {
		t.Error("a missing file must give nil")
	}
}
