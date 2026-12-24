package install

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const addr = "127.0.0.1:47821"

func write(t *testing.T, s string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func read(t *testing.T, p string) map[string]any {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func TestInstallKeepsExistingSettings(t *testing.T) {
	p := write(t, `{"model":"opus","hooks":{"Stop":[{"hooks":[{"type":"command","command":"echo mine"}]}]}}`)
	added, err := Install("claude", p, addr)
	if err != nil || len(added) != len(Events) {
		t.Fatalf("added=%v err=%v", added, err)
	}
	m := read(t, p)
	if m["model"] != "opus" {
		t.Fatal("lost unrelated setting")
	}
	stop := m["hooks"].(map[string]any)["Stop"].([]any)
	if len(stop) != 2 {
		t.Fatalf("Stop hooks = %d, want 2 (user's + ours)", len(stop))
	}
	if _, err := os.Stat(p + ".agentchi.bak"); err != nil {
		t.Fatal("no backup written")
	}
}

func TestInstallIsIdempotent(t *testing.T) {
	p := write(t, `{}`)
	if _, err := Install("claude", p, addr); err != nil {
		t.Fatal(err)
	}
	added, err := Install("claude", p, addr)
	if err != nil || len(added) != 0 {
		t.Fatalf("second install added=%v err=%v", added, err)
	}
}

func TestUninstallRestoresUserHooks(t *testing.T) {
	orig := `{"hooks":{"Stop":[{"hooks":[{"type":"command","command":"echo mine"}]}]}}`
	p := write(t, orig)
	if _, err := Install("claude", p, addr); err != nil {
		t.Fatal(err)
	}
	removed, err := Uninstall(p)
	if err != nil || len(removed) != len(Events) {
		t.Fatalf("removed=%v err=%v", removed, err)
	}
	m := read(t, p)
	hooks := m["hooks"].(map[string]any)
	if len(hooks) != 1 || len(hooks["Stop"].([]any)) != 1 {
		t.Fatalf("user hook not preserved: %v", hooks)
	}
	on, _ := Status("claude", p)
	if len(on) != 0 {
		t.Fatalf("status after uninstall = %v", on)
	}
}

func TestMissingFileAndBadJSON(t *testing.T) {
	p := filepath.Join(t.TempDir(), "nested", "settings.json")
	if _, err := Install("claude", p, addr); err != nil {
		t.Fatalf("missing file should be created: %v", err)
	}
	bad := write(t, `{not json`)
	if _, err := Install("claude", bad, addr); err == nil {
		t.Fatal("bad JSON must be an error, not overwritten")
	}
}

func TestPermissionHookBlocksWithLongTimeout(t *testing.T) {
	p := write(t, `{}`)
	if _, err := Install("claude", p, addr); err != nil {
		t.Fatal(err)
	}
	h := read(t, p)["hooks"].(map[string]any)["PermissionRequest"].([]any)[0].(map[string]any)["hooks"].([]any)[0].(map[string]any)
	cmd, _ := h["command"].(string)
	if !strings.Contains(cmd, "/permission?host=") || !strings.HasSuffix(cmd, Marker) {
		t.Fatalf("command %q", cmd)
	}
	if h["timeout"] != float64(PermissionTimeout) {
		t.Fatalf("timeout %v", h["timeout"])
	}
	// Stop and the other hooks stay fire-and-forget with no custom timeout.
	s := read(t, p)["hooks"].(map[string]any)["Stop"].([]any)[0].(map[string]any)["hooks"].([]any)[0].(map[string]any)
	if _, has := s["timeout"]; has {
		t.Fatalf("Stop hook %v", s)
	}
	u := read(t, p)["hooks"].(map[string]any)["UserPromptSubmit"].([]any)[0].(map[string]any)["hooks"].([]any)[0].(map[string]any)
	if _, has := u["timeout"]; has {
		t.Fatalf("UserPromptSubmit hook %v", u)
	}
}

func TestPreToolUseHookOnlyMatchesQuestions(t *testing.T) {
	p := write(t, `{}`)
	if _, err := Install("claude", p, addr); err != nil {
		t.Fatal(err)
	}
	e := read(t, p)["hooks"].(map[string]any)["PreToolUse"].([]any)[0].(map[string]any)
	h := e["hooks"].([]any)[0].(map[string]any)
	if e["matcher"] != "AskUserQuestion" || !strings.Contains(h["command"].(string), "/permission?host=") || h["timeout"] != float64(PermissionTimeout) {
		t.Fatalf("entry %v", e)
	}
}

func TestMissing(t *testing.T) {
	if m := Missing("claude", Events); len(m) != 0 {
		t.Fatalf("%v", m)
	}
	if m := Missing("claude", []string{"Stop"}); len(m) != len(Events)-1 {
		t.Fatalf("%v", m)
	}
}

func TestInstallCodex(t *testing.T) {
	p := write(t, `{"hooks":{"Stop":[{"matcher":"","hooks":[{"type":"command","command":"echo mine"}]}]}}`)
	added, err := Install("codex", p, addr)
	if err != nil || len(added) != len(CodexEvents) {
		t.Fatalf("added=%v err=%v", added, err)
	}
	hooks := read(t, p)["hooks"].(map[string]any)
	if len(hooks) != len(CodexEvents) || len(hooks["Stop"].([]any)) != 2 {
		t.Fatalf("hooks %v", hooks)
	}
	perm := hooks["PermissionRequest"].([]any)[0].(map[string]any)["hooks"].([]any)[0].(map[string]any)
	if c := perm["command"].(string); !strings.Contains(c, "/permission?host=$(hostname)&agent=codex") || perm["timeout"] != float64(PermissionTimeout) {
		t.Fatalf("permission hook %v", perm)
	}
	pre := hooks["PreToolUse"].([]any)[0].(map[string]any)
	if c := pre["hooks"].([]any)[0].(map[string]any)["command"].(string); !strings.Contains(c, "/event?host=$(hostname)&agent=codex") {
		t.Fatalf("PreToolUse is a plain event for Codex: %s", c)
	}
	if on, _ := Status("codex", p); len(on) != len(CodexEvents) {
		t.Fatalf("status %v", on)
	}
	if _, err := Uninstall(p); err != nil {
		t.Fatal(err)
	}
	if hooks := read(t, p)["hooks"].(map[string]any); len(hooks) != 1 || len(hooks["Stop"].([]any)) != 1 {
		t.Fatalf("uninstall left %v", hooks)
	}
}

// A settings.json written by an older Agentchi gets its Stop hook upgraded in place (token usage), without a second entry.
func TestInstallUpgradesOldStopHook(t *testing.T) {
	old := `{"hooks":{"Stop":[{"hooks":[{"type":"command","command":"curl -s -m 2 -X POST \"http://127.0.0.1:47821/event?host=$(hostname)\" --data-binary @- >/dev/null 2>&1 || true # agentchi"}]}]}}`
	p := write(t, old)
	added, err := Install("claude", p, "127.0.0.1:47821")
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, ev := range added {
		found = found || ev == "Stop"
	}
	if !found {
		t.Fatalf("Stop not upgraded: %v", added)
	}
	stop := read(t, p)["hooks"].(map[string]any)["Stop"].([]any)
	if len(stop) != 1 || !strings.Contains(stop[0].(map[string]any)["hooks"].([]any)[0].(map[string]any)["command"].(string), "python3") {
		t.Fatalf("Stop hooks: %v", stop)
	}
	if again, _ := Install("claude", p, "127.0.0.1:47821"); len(again) != 0 {
		t.Fatalf("not idempotent: %v", again)
	}
}

// The Stop command really adds the usage of the transcript: one count per message id, the last repeat wins.
func TestStopCommandSumsTranscript(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 not installed")
	}
	dir := t.TempDir()
	tr := filepath.Join(dir, "t.jsonl")
	lines := []string{
		`{"type":"user","message":{"role":"user","content":"hi"}}`,
		`{"type":"assistant","message":{"id":"m1","model":"claude-opus-5-5","usage":{"input_tokens":5,"output_tokens":1,"cache_read_input_tokens":100,"cache_creation_input_tokens":10}}}`,
		`{"type":"assistant","message":{"id":"m1","model":"claude-opus-5-5","usage":{"input_tokens":5,"output_tokens":9,"cache_read_input_tokens":100,"cache_creation_input_tokens":10}}}`,
		`not json`,
		`{"type":"assistant","message":{"id":"m2","model":"claude-haiku-5-5","usage":{"input_tokens":2,"output_tokens":3}}}`,
		`{"type":"assistant","isSidechain":true,"message":{"id":"m3","model":"x","usage":{"input_tokens":99}}}`,
	}
	os.WriteFile(tr, []byte(strings.Join(lines, "\n")+"\n"), 0o644)
	// Replace curl by cat so the command prints what it would post.
	cmd := strings.Replace(StopCommand("127.0.0.1:1", "claude"), `curl -s -m 2 -X POST "http://127.0.0.1:1/event?host=$(hostname)" --data-binary @- >/dev/null 2>&1`, "cat", 1)
	c := exec.Command("sh", "-c", cmd)
	c.Stdin = strings.NewReader(`{"session_id":"s","hook_event_name":"Stop","transcript_path":"` + tr + `"}`)
	out, err := c.Output()
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		SessionID string `json:"session_id"`
		Usage     struct {
			ByModel map[string][4]int64 `json:"by_model"`
		} `json:"agentchi_usage"`
	}
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	if got.Usage.ByModel["claude-opus-5-5"] != [4]int64{5, 9, 100, 10} || got.Usage.ByModel["claude-haiku-5-5"] != [4]int64{2, 3, 0, 0} || len(got.Usage.ByModel) != 2 {
		t.Fatalf("usage %v", got.Usage.ByModel)
	}
	// No transcript: the original payload goes through untouched.
	c = exec.Command("sh", "-c", cmd)
	c.Stdin = strings.NewReader(`{"session_id":"s","hook_event_name":"Stop"}`)
	out, _ = c.Output()
	if strings.TrimSpace(string(out)) != `{"session_id":"s","hook_event_name":"Stop"}` {
		t.Fatalf("fallback payload %q", out)
	}
}

// PostToolUse must let the server's reply reach Claude Code (the real whip answers with additionalContext).
func TestPostToolUseKeepsStdout(t *testing.T) {
	p := write(t, `{}`)
	if _, err := Install("claude", p, "127.0.0.1:47821"); err != nil {
		t.Fatal(err)
	}
	h := read(t, p)["hooks"].(map[string]any)
	cmd := func(ev string) string {
		return h[ev].([]any)[0].(map[string]any)["hooks"].([]any)[0].(map[string]any)["command"].(string)
	}
	if c := cmd("PostToolUse"); strings.Contains(c, ">/dev/null 2>&1") || !strings.Contains(c, "curl -sf") {
		t.Fatalf("PostToolUse command hides stdout: %s", c)
	}
	if !strings.Contains(cmd("UserPromptSubmit"), ">/dev/null 2>&1") {
		t.Fatal("other hooks stay silent")
	}
}

// The Codex Stop command reads the running total of the rollout (last token_count) and the model of the last turn.
func TestCodexStopCommandReadsRollout(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 not installed")
	}
	dir := t.TempDir()
	tr := filepath.Join(dir, "rollout.jsonl")
	lines := []string{
		`{"type":"session_meta","payload":{"id":"x"}}`,
		`{"type":"turn_context","payload":{"model":"gpt-5.5"}}`,
		`{"type":"event_msg","payload":{"type":"token_count","info":null}}`,
		`{"type":"event_msg","payload":{"type":"token_count","info":{"total_token_usage":{"input_tokens":100,"cached_input_tokens":60,"output_tokens":7,"total_tokens":107}}}}`,
		`{"type":"event_msg","payload":{"type":"token_count","info":{"total_token_usage":{"input_tokens":300,"cached_input_tokens":200,"output_tokens":20,"total_tokens":320}}}}`,
	}
	os.WriteFile(tr, []byte(strings.Join(lines, "\n")+"\n"), 0o644)
	cmd := strings.Replace(StopCommand("127.0.0.1:1", "codex"), `curl -s -m 2 -X POST "http://127.0.0.1:1/event?host=$(hostname)&agent=codex" --data-binary @- >/dev/null 2>&1`, "cat", 1)
	if !strings.Contains(cmd, "cat ") && !strings.Contains(cmd, "| cat") {
		t.Fatalf("curl not replaced: %s", cmd)
	}
	c := exec.Command("sh", "-c", cmd)
	c.Stdin = strings.NewReader(`{"session_id":"s","hook_event_name":"Stop","transcript_path":"` + tr + `"}`)
	out, err := c.Output()
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		Usage struct {
			ByModel map[string][4]int64 `json:"by_model"`
		} `json:"agentchi_usage"`
	}
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	if got.Usage.ByModel["gpt-5.5"] != [4]int64{100, 20, 200, 0} || len(got.Usage.ByModel) != 1 {
		t.Fatalf("usage %v", got.Usage.ByModel)
	}
	// A rollout without any count: the payload goes through untouched.
	os.WriteFile(tr, []byte(lines[0]+"\n"), 0o644)
	c = exec.Command("sh", "-c", cmd)
	c.Stdin = strings.NewReader(`{"session_id":"s","hook_event_name":"Stop","transcript_path":"` + tr + `"}`)
	out, _ = c.Output()
	if strings.Contains(string(out), "agentchi_usage") {
		t.Fatalf("usage invented: %s", out)
	}
}

func TestStatuslineWrapAndRestore(t *testing.T) {
	p := write(t, `{"model":"x","statusLine":{"type":"command","command":"jq -r .model.display_name","padding":2}}`)
	on, err := InstallStatusline(p, addr)
	if err != nil || !on {
		t.Fatal(on, err)
	}
	sl := read(t, p)["statusLine"].(map[string]any)
	cmd := sl["command"].(string)
	if !strings.HasSuffix(cmd, StatusMarker) || sl["padding"] != float64(2) || statusOrigOf(cmd) != "jq -r .model.display_name" {
		t.Fatalf("%v", sl)
	}
	if again, _ := InstallStatusline(p, addr); again {
		t.Fatal("not idempotent")
	}
	if ok, _ := StatuslineStatus(p); !ok {
		t.Fatal("status")
	}
	if off, err := UninstallStatusline(p); err != nil || !off {
		t.Fatal(off, err)
	}
	if got := read(t, p)["statusLine"].(map[string]any)["command"]; got != "jq -r .model.display_name" {
		t.Fatalf("not restored: %v", got)
	}
	// No status line of their own: it is removed again.
	p = write(t, `{}`)
	InstallStatusline(p, addr)
	if _, has := read(t, p)["statusLine"]; !has {
		t.Fatal("not installed")
	}
	UninstallStatusline(p)
	if _, has := read(t, p)["statusLine"]; has {
		t.Fatal("not removed")
	}
}

// The wrapper prints what the user's own status line prints.
func TestStatuslineKeepsUsersOutput(t *testing.T) {
	cmd := StatuslineCommand("127.0.0.1:1", `cat | tr a-z A-Z`)
	c := exec.Command("sh", "-c", cmd)
	c.Stdin = strings.NewReader("hello")
	out, err := c.Output()
	if err != nil || string(out) != "HELLO" {
		t.Fatalf("%q %v", out, err)
	}
}

func TestWindowsHooks(t *testing.T) {
	Windows, HookExe = true, `C:\Apps\agentchi-hook.exe`
	defer func() { Windows, HookExe = false, "agentchi-hook.exe" }()
	dir := t.TempDir()
	cl, cx := filepath.Join(dir, "settings.json"), filepath.Join(dir, "hooks.json")
	if _, err := Install("claude", cl, "127.0.0.1:47821"); err != nil {
		t.Fatal(err)
	}
	if _, err := Install("codex", cx, "127.0.0.1:47821"); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(cl)
	for _, want := range []string{`"type": "http"`, `http://127.0.0.1:47821/event?via=agentchi`, `http://127.0.0.1:47821/permission?via=agentchi`} {
		if !strings.Contains(string(b), want) {
			t.Errorf("claude settings lack %q:\n%s", want, b)
		}
	}
	if strings.Contains(string(b), "curl") {
		t.Error("no curl on Windows")
	}
	b, _ = os.ReadFile(cx)
	if !strings.Contains(string(b), `C:\\Apps\\agentchi-hook.exe permission --agent codex`) || !strings.Contains(string(b), "commandWindows") {
		t.Errorf("codex hooks wrong:\n%s", b)
	}
	if on, _ := Status("claude", cl); len(on) != len(Events) {
		t.Errorf("status sees %v", on)
	}
	if added, _ := Install("claude", cl, "127.0.0.1:47821"); len(added) != 0 {
		t.Errorf("a second install must change nothing, added %v", added)
	}
	if rm, _ := Uninstall(cx); len(rm) != len(CodexEvents) {
		t.Errorf("uninstall removed %v", rm)
	}
}
