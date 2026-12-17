package hook

import (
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
