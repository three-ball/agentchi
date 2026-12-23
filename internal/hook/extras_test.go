package hook

import (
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
