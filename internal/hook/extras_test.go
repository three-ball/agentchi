package hook

import (
	"errors"
	"github.com/three-ball/agentchi/internal/state"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGitAction(t *testing.T) {
	for cmd, want := range map[string]string{
		"git commit -m x": "commit",
		"git add . && git commit -m 'a' && git push origin main": "push",
		"git -C /tmp/repo push":                                  "push",
		"git push --dry-run":                                     "",
		"git status":                                             "",
		"echo git commit":                                        "commit",
		"git log --oneline":                                      "",
		"npm run git-push":                                       "",
	} {
		if got := GitAction(cmd); got != want {
			t.Errorf("GitAction(%q) = %q, want %q", cmd, got, want)
		}
	}
}

func TestToolKind(t *testing.T) {
	for name, want := range map[string]string{"Read": "read", "Grep": "read", "Edit": "edit", "Write": "edit", "Bash": "run", "WebSearch": "search", "Task": ""} {
		if got := ToolKind(name); got != want {
			t.Errorf("ToolKind(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestParseToolAndGit(t *testing.T) {
	e, err := ParseClaude(strings.NewReader(`{"session_id":"a","hook_event_name":"PostToolUse","tool_name":"Bash","tool_input":{"command":"git push"}}`), "h")
	if err != nil || e.Tool != "run" || e.Git != "push" {
		t.Fatalf("got %+v, %v", e, err)
	}
	e, _ = ParseClaude(strings.NewReader(`{"session_id":"a","hook_event_name":"PostToolUseFailure","tool_name":"Bash","tool_input":{"command":"git push"}}`), "h")
	if e.Git != "" || e.Tool != "run" {
		t.Fatalf("a failed push must not cheer: %+v", e)
	}
	e, _ = Parse(strings.NewReader(`{"session_id":"a","hook_event_name":"PostToolUse","tool_name":"Bash","tool_input":{"command":"git push"},"tool_response":"error: failed to push some refs\n ! [rejected] main -> main"}`), "h", "codex")
	if e.Git != "" {
		t.Fatalf("a rejected codex push must not cheer: %+v", e)
	}
	e, _ = Parse(strings.NewReader(`{"session_id":"a","hook_event_name":"PostToolUse","tool_name":"Bash","tool_input":{"command":"git commit -m x"},"tool_response":"[main abc] x"}`), "h", "codex")
	if e.Git != "commit" {
		t.Fatalf("codex commit: %+v", e)
	}
}

func TestCodexHelperSessionIsIgnored(t *testing.T) {
	dir := t.TempDir()
	guardian := filepath.Join(dir, "g.jsonl")
	user := filepath.Join(dir, "u.jsonl")
	os.WriteFile(guardian, []byte(`{"payload":{"id":"g","source":{"subagent":{"other":"guardian"}}}}`+"\n{}\n"), 0o600)
	os.WriteFile(user, []byte(`{"payload":{"id":"u","source":"vscode"}}`+"\n{}\n"), 0o600)
	body := func(p string) *strings.Reader {
		return strings.NewReader(`{"session_id":"s","cwd":"/x","hook_event_name":"PreToolUse","transcript_path":"` + p + `"}`)
	}
	if _, err := Parse(body(guardian), "local", "codex"); !errors.Is(err, ErrIgnored) {
		t.Fatalf("guardian rollout must be ignored, got %v", err)
	}
	if e, err := Parse(body(user), "local", "codex"); err != nil || e.Status != state.Working {
		t.Fatalf("user rollout: %v %v", e, err)
	}
	if _, err := Parse(body(guardian), "local", "claude"); err != nil {
		t.Fatal("Claude payloads are never filtered")
	}
	if e, _ := Parse(strings.NewReader(`{"session_id":"s","hook_event_name":"Interrupt"}`), "local", "codex"); e.Status != state.Idle {
		t.Fatal("Interrupt ends the turn")
	}
}
