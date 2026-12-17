package perm

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

const payload = `{"session_id":"s1","cwd":"/work/web-shop","hook_event_name":"PermissionRequest","tool_name":"Bash",
"tool_input":{"command":"npm test\n  --silent","description":"run tests"},
"permission_suggestions":[{"type":"addRules","rules":[{"toolName":"Bash","ruleContent":"npm test:*"}],"behavior":"allow","destination":"localSettings"},{"type":"setMode","mode":"acceptEdits","destination":"session"}]}`

func TestParse(t *testing.T) {
	p, err := Parse(strings.NewReader(payload), "vps", "claude")
	if err != nil {
		t.Fatal(err)
	}
	r := p.Request
	if r.Tool != "Bash" || r.Name != "web-shop" || r.Host != "vps" || r.Summary != "npm test --silent" {
		t.Fatalf("got %+v", r)
	}
	if len(r.Suggestions) != 2 || r.Suggestions[0].Text != "Bash(npm test:*)" || r.Suggestions[1].Text != "acceptEdits" {
		t.Fatalf("suggestions %+v", r.Suggestions)
	}
	for _, bad := range []string{``, `{}`, `{"session_id":"s"}`} {
		if _, err := Parse(strings.NewReader(bad), "h", "claude"); err == nil {
			t.Errorf("%q: want error", bad)
		}
	}
}

func TestDescribeLongAndGeneric(t *testing.T) {
	s, d := describe(json.RawMessage(`{"file_path":"` + strings.Repeat("a", 300) + `"}`))
	if len([]rune(s)) != 160 || len([]rune(d)) != 300 {
		t.Fatalf("lens %d %d", len([]rune(s)), len([]rune(d)))
	}
	s, _ = describe(json.RawMessage(`{"x":1}`))
	if s != `{"x":1}` {
		t.Fatalf("generic summary %q", s)
	}
}

func start(b *Broker, r Request, timeout time.Duration) (chan struct{}, <-chan result) {
	done := make(chan struct{})
	out := make(chan result, 1)
	go func() { d, o := b.Wait(r, timeout, done); out <- result{d, o} }()
	for i := 0; i < 200 && len(b.List()) == 0; i++ {
		time.Sleep(5 * time.Millisecond)
	}
	return done, out
}

type result struct {
	d Decision
	o Outcome
}

func TestDecide(t *testing.T) {
	p, _ := Parse(strings.NewReader(payload), "vps", "claude")
	b := New()
	_, out := start(b, p.Request, time.Second)
	l := b.List()
	if len(l) != 1 {
		t.Fatal("not listed")
	}
	if err := b.Decide(l[0].ID, "s0"); err != nil {
		t.Fatal(err)
	}
	r := <-out
	if r.o != Decided || !r.d.Allow || r.d.Suggestion == nil {
		t.Fatalf("got %+v", r)
	}
	var o struct {
		H struct {
			D struct {
				Behavior string
				Up       []json.RawMessage `json:"updatedPermissions"`
			} `json:"decision"`
			Name string `json:"hookEventName"`
		} `json:"hookSpecificOutput"`
	}
	if err := json.Unmarshal(Output(r.d), &o); err != nil || o.H.D.Behavior != "allow" || len(o.H.D.Up) != 1 || o.H.Name != "PermissionRequest" {
		t.Fatalf("output %s (%v)", Output(r.d), err)
	}
	if len(b.List()) != 0 {
		t.Fatal("still listed")
	}
	if err := b.Decide(l[0].ID, "allow"); err != ErrUnknown {
		t.Fatalf("second decide: %v", err)
	}
}

func TestDenyOutput(t *testing.T) {
	var o struct {
		H struct {
			D map[string]any `json:"decision"`
		} `json:"hookSpecificOutput"`
	}
	if err := json.Unmarshal(Output(Decision{}), &o); err != nil {
		t.Fatal(err)
	}
	d := o.H.D
	if d["behavior"] != "deny" || d["message"] == "" || d["interrupt"] != false {
		t.Fatalf("%v", d)
	}
}

func TestTimeoutCancelAndBadChoice(t *testing.T) {
	b := New()
	if _, o := b.Wait(Request{Host: "h", SessionID: "a"}, 20*time.Millisecond, nil); o != TimedOut {
		t.Fatalf("outcome %v", o)
	}
	_, out := start(b, Request{Host: "h", SessionID: "a"}, time.Second)
	id := b.List()[0].ID
	if err := b.Decide(id, "s3"); err == nil || err == ErrUnknown {
		t.Fatalf("bad suggestion: %v", err)
	}
	if err := b.Decide(id, "maybe"); err == nil {
		t.Fatal("bad choice accepted")
	}
	b.CancelSession("other", "a") // other host: must not cancel
	if len(b.List()) != 1 {
		t.Fatal("cancelled the wrong host")
	}
	b.CancelSession("h", "a")
	if r := <-out; r.o != Cancelled {
		t.Fatalf("outcome %v", r.o)
	}
	done, out := start(b, Request{Host: "h", SessionID: "b"}, time.Second)
	close(done)
	if r := <-out; r.o != Cancelled {
		t.Fatalf("client gone: %v", r.o)
	}
}

func TestCodexReply(t *testing.T) {
	r := Request{Agent: "codex", Hook: "PermissionRequest"}
	if got := string(Reply(r, Decision{Allow: true})); got != `{"hookSpecificOutput":{"decision":{"behavior":"allow"},"hookEventName":"PermissionRequest"}}` {
		t.Fatal(got)
	}
	if got := string(Reply(r, Decision{})); !strings.Contains(got, `"behavior":"deny"`) || !strings.Contains(got, `"message":"Denied from Agentchi"`) || strings.Contains(got, "interrupt") {
		t.Fatal(got)
	}
}
