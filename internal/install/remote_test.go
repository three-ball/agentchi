package install

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func py(t *testing.T, action, addr, path string, agent ...string) RemoteResult {
	t.Helper()
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 not installed")
	}
	f := filepath.Join(t.TempDir(), "r.py")
	os.WriteFile(f, []byte(remoteScript), 0o644)
	out, err := exec.Command("python3", append([]string{f, action, addr, path}, agent...)...).CombinedOutput()
	if err != nil {
		t.Fatalf("%s: %v\n%s", action, err, out)
	}
	var r RemoteResult
	if err := json.Unmarshal(out, &r); err != nil {
		t.Fatal(err, string(out))
	}
	return r
}

// The python installer and the Go installer must produce the same file.
func TestRemoteMatchesGo(t *testing.T) {
	dir := t.TempDir()
	seed := `{"model":"x","hooks":{"Stop":[{"hooks":[{"type":"command","command":"echo hi"}]}]}}`
	a, b := filepath.Join(dir, "a.json"), filepath.Join(dir, "b.json")
	os.WriteFile(a, []byte(seed), 0o644)
	os.WriteFile(b, []byte(seed), 0o644)
	if _, err := Install("claude", a, "127.0.0.1:47821"); err != nil {
		t.Fatal(err)
	}
	r := py(t, "install", "127.0.0.1:47821", b)
	if len(r.Events) != len(Events) {
		t.Fatalf("events %v", r.Events)
	}
	ja, jb := map[string]any{}, map[string]any{}
	ba, _ := os.ReadFile(a)
	bb, _ := os.ReadFile(b)
	json.Unmarshal(ba, &ja)
	json.Unmarshal(bb, &jb)
	if !reflect.DeepEqual(ja, jb) {
		t.Fatalf("differ:\n%s\n%s", ba, bb)
	}
	if again := py(t, "install", "127.0.0.1:47821", b); len(again.Events) != 0 {
		t.Fatalf("not idempotent: %v", again.Events)
	}
	if st := py(t, "status", "x", b); len(st.Events) != len(Events) {
		t.Fatalf("status %v", st.Events)
	}
	if _, err := os.Stat(b + ".agentchi.bak"); err != nil {
		t.Fatal("no backup")
	}
	py(t, "uninstall", "x", b)
	left, _ := os.ReadFile(b)
	if strings.Contains(string(left), "agentchi") || !strings.Contains(string(left), "echo hi") {
		t.Fatalf("uninstall wrong: %s", left)
	}
}

func TestRemoteCodexMatchesGo(t *testing.T) {
	dir := t.TempDir()
	seed := `{"hooks":{"Stop":[{"matcher":"","hooks":[{"type":"command","command":"echo hi"}]}]}}`
	a, b := filepath.Join(dir, "a.json"), filepath.Join(dir, "b.json")
	os.WriteFile(a, []byte(seed), 0o644)
	os.WriteFile(b, []byte(seed), 0o644)
	if _, err := Install("codex", a, "127.0.0.1:47821"); err != nil {
		t.Fatal(err)
	}
	if r := py(t, "install", "127.0.0.1:47821", b, "codex"); len(r.Events) != len(CodexEvents) {
		t.Fatalf("events %v", r.Events)
	}
	ja, jb := map[string]any{}, map[string]any{}
	ba, _ := os.ReadFile(a)
	bb, _ := os.ReadFile(b)
	json.Unmarshal(ba, &ja)
	json.Unmarshal(bb, &jb)
	if !reflect.DeepEqual(ja, jb) {
		t.Fatalf("differ:\n%s\n%s", ba, bb)
	}
	if st := py(t, "status", "x", b, "codex"); len(st.Events) != len(CodexEvents) {
		t.Fatalf("status %v", st.Events)
	}
}

func TestRemoteStatuslineMatchesGo(t *testing.T) {
	dir := t.TempDir()
	seed := `{"statusLine":{"type":"command","command":"echo hi 'there'","padding":1}}`
	a, b := filepath.Join(dir, "a.json"), filepath.Join(dir, "b.json")
	os.WriteFile(a, []byte(seed), 0o644)
	os.WriteFile(b, []byte(seed), 0o644)
	if _, err := InstallStatusline(a, "127.0.0.1:47821"); err != nil {
		t.Fatal(err)
	}
	if r := py(t, "install", "127.0.0.1:47821", b, "claude", "statusline"); !r.Statusline {
		t.Fatalf("%+v", r)
	}
	ja, jb := map[string]any{}, map[string]any{}
	ba, _ := os.ReadFile(a)
	bb, _ := os.ReadFile(b)
	json.Unmarshal(ba, &ja)
	json.Unmarshal(bb, &jb)
	if !reflect.DeepEqual(ja["statusLine"], jb["statusLine"]) {
		t.Fatalf("differ:\n%s\n%s", ba, bb)
	}
	if r := py(t, "status", "x", b, "claude"); !r.Statusline {
		t.Fatal("status")
	}
	if r := py(t, "uninstall", "x", b, "claude"); !r.Statusline {
		t.Fatal("uninstall")
	}
	left, _ := os.ReadFile(b)
	if !strings.Contains(string(left), "echo hi 'there'") || strings.Contains(string(left), "agentchi") {
		t.Fatalf("not restored: %s", left)
	}
}
