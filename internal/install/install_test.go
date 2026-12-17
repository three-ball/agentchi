package install

import (
	"encoding/json"
	"os"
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
	// The other hooks stay fire-and-forget with no custom timeout.
	s := read(t, p)["hooks"].(map[string]any)["Stop"].([]any)[0].(map[string]any)["hooks"].([]any)[0].(map[string]any)
	if _, has := s["timeout"]; has || !strings.Contains(s["command"].(string), "/event?host=") {
		t.Fatalf("Stop hook %v", s)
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
