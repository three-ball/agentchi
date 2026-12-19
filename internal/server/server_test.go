package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/three-ball/agentchi/internal/config"
	"github.com/three-ball/agentchi/internal/perm"
	"github.com/three-ball/agentchi/internal/state"
	"github.com/three-ball/agentchi/internal/whip"
)

func TestEventThenState(t *testing.T) {
	store := state.NewStore()
	h := Handler(store, "en", nil, nil)

	req := httptest.NewRequest(http.MethodPost, "/event?host=vps",
		strings.NewReader(`{"session_id":"s1","cwd":"/w/api","hook_event_name":"Notification"}`))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("POST /event = %d, want 204", rec.Code)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/state", nil))
	var snap state.Snapshot
	if err := json.Unmarshal(rec.Body.Bytes(), &snap); err != nil {
		t.Fatal(err)
	}
	if snap.Top != "need" || len(snap.Sessions) != 1 || snap.Sessions[0].Host != "vps" {
		t.Fatalf("unexpected snapshot: %+v", snap)
	}
}

func TestBadEvent(t *testing.T) {
	h := Handler(state.NewStore(), "en", nil, nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/event", strings.NewReader(`{}`)))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("code = %d, want 400", rec.Code)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/event", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("code = %d, want 405", rec.Code)
	}
}

func TestWindowResize(t *testing.T) {
	var gw, gh int
	win := &WindowOps{
		Resize: func(w, h int) Flips { gw, gh = w, h; return Flips{Y: true} },
		Flips:  func() Flips { return Flips{Y: true} },
	}
	h := Handler(state.NewStore(), "en", win, nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/window", strings.NewReader(`{"W":400,"H":300}`)))
	if rec.Code != http.StatusOK || gw != 400 || gh != 300 || !strings.Contains(rec.Body.String(), `"y":true`) {
		t.Fatalf("code=%d size=%dx%d body=%s", rec.Code, gw, gh, rec.Body)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/window", strings.NewReader(`{"W":5,"H":300}`)))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("tiny size code=%d, want 400", rec.Code)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/state", nil))
	var st struct{ Flip Flips }
	if err := json.Unmarshal(rec.Body.Bytes(), &st); err != nil || !st.Flip.Y || st.Flip.X {
		t.Fatalf("state flip = %+v (%v), body %s", st.Flip, err, rec.Body)
	}
}

func TestWindowShape(t *testing.T) {
	var got []Rect
	h := Handler(state.NewStore(), "en", &WindowOps{Shape: func(r []Rect) error { got = r; return nil }}, nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/shape", strings.NewReader(`{"Rects":[{"X":1,"Y":2,"W":3,"H":4}]}`)))
	if rec.Code != http.StatusNoContent || len(got) != 1 || got[0] != (Rect{1, 2, 3, 4}) {
		t.Fatalf("code=%d got=%v", rec.Code, got)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/shape", strings.NewReader(`nope`)))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("bad body code=%d, want 400", rec.Code)
	}
	// Without a window (tests, headless) the endpoint is not available.
	rec = httptest.NewRecorder()
	Handler(state.NewStore(), "en", nil, nil).ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/shape", strings.NewReader(`{}`)))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("code=%d, want 405", rec.Code)
	}
}

func TestSettings(t *testing.T) {
	cur := config.Settings{Scale: 3}
	win := &WindowOps{
		Settings: func() (string, config.Settings) {
			if cur.Lang != "" {
				return cur.Lang, cur
			}
			return "en", cur
		},
		SetSettings: func(s config.Settings) { cur = s },
	}
	h := Handler(state.NewStore(), "en", win, nil)
	post := func(body string) int {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/settings", strings.NewReader(body)))
		return rec.Code
	}
	if c := post(`{"Lang":"vi"}`); c != http.StatusNoContent || cur.Lang != "vi" || cur.Scale != 3 {
		t.Fatalf("lang: code=%d cur=%+v", c, cur)
	}
	if c := post(`{"Scale":4}`); c != http.StatusNoContent || cur.Lang != "vi" || cur.Scale != 4 {
		t.Fatalf("scale keeps the language: code=%d cur=%+v", c, cur)
	}
	if c := post(`{"Scale":6}`); c != http.StatusNoContent || cur.Scale != 6 {
		t.Fatalf("6x: code=%d cur=%+v", c, cur)
	}
	if c := post(`{"Scale":7}`); c != http.StatusBadRequest || cur.Scale != 6 {
		t.Fatalf("bad scale: code=%d cur=%+v", c, cur)
	}
	if c := post(`{"Theme":"honey","Sound":"high"}`); c != http.StatusNoContent || cur.Theme != "honey" || cur.Sound != "high" || cur.Scale != 6 {
		t.Fatalf("theme and sound: code=%d cur=%+v", c, cur)
	}
	if c := post(`{"Theme":"neon"}`); c != http.StatusBadRequest || cur.Theme != "honey" {
		t.Fatalf("bad theme: code=%d cur=%+v", c, cur)
	}
	if c := post(`{"Sound":"loud"}`); c != http.StatusBadRequest || cur.Sound != "high" {
		t.Fatalf("bad sound: code=%d cur=%+v", c, cur)
	}
	if c := post(`{"Lang":"fr"}`); c != http.StatusBadRequest || cur.Lang != "vi" {
		t.Fatalf("bad lang: code=%d cur=%+v", c, cur)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/state", nil))
	var st struct {
		Lang  string
		Scale int
		Theme string
		Sound string
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &st); err != nil || st.Lang != "vi" || st.Scale != 6 || st.Theme != "honey" || st.Sound != "high" {
		t.Fatalf("state: %+v (%v)", st, err)
	}
}

const permBody = `{"session_id":"s1","cwd":"/w/api","hook_event_name":"PermissionRequest","tool_name":"Bash","tool_input":{"command":"rm -rf build"},"permission_suggestions":[{"type":"addRules","rules":[{"toolName":"Bash","ruleContent":"rm -rf build"}],"behavior":"allow","destination":"localSettings"}]}`

// postPermission sends a permission request in the background and returns a channel with the recorded response.
func postPermission(h http.Handler, body string) <-chan *httptest.ResponseRecorder {
	out := make(chan *httptest.ResponseRecorder, 1)
	go func() {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/permission?host=vps", strings.NewReader(body)))
		out <- rec
	}()
	return out
}

func waitPending(t *testing.T, b *perm.Broker) perm.Request {
	t.Helper()
	for i := 0; i < 400; i++ {
		if l := b.List(); len(l) > 0 {
			return l[0]
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("request never became pending")
	return perm.Request{}
}

func TestPermissionAllowFlow(t *testing.T) {
	store, b := state.NewStore(), perm.New()
	h := Handler(store, "en", nil, nil, WithPermissions(b, 5*time.Second))
	ui := UIHandler(b)
	res := postPermission(h, permBody)
	req := waitPending(t, b)
	if req.Tool != "Bash" || req.Summary != "rm -rf build" || req.Host != "vps" || len(req.Suggestions) != 1 {
		t.Fatalf("pending %+v", req)
	}
	if snap := store.Snapshot(); snap.Top != "need" {
		t.Fatalf("pet should ask for you while waiting, got %q", snap.Top)
	}
	rec := httptest.NewRecorder()
	ui.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/ui/permissions", nil))
	if !strings.Contains(rec.Body.String(), `"tool":"Bash"`) {
		t.Fatalf("list: %s", rec.Body.String())
	}
	rec = httptest.NewRecorder()
	ui.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/ui/permissions/decide", strings.NewReader(`{"ID":"`+req.ID+`","Choice":"s0"}`)))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("decide = %d %s", rec.Code, rec.Body.String())
	}
	got := <-res
	if got.Code != http.StatusOK || !strings.Contains(got.Body.String(), `"behavior":"allow"`) || !strings.Contains(got.Body.String(), `"updatedPermissions"`) {
		t.Fatalf("hook answer %d %s", got.Code, got.Body.String())
	}
	if snap := store.Snapshot(); snap.Top != "working" {
		t.Fatalf("after the answer the session works again, got %q", snap.Top)
	}
	rec = httptest.NewRecorder()
	ui.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/ui/permissions/decide", strings.NewReader(`{"ID":"`+req.ID+`","Choice":"deny"}`)))
	if rec.Code != http.StatusGone {
		t.Fatalf("late answer = %d, want 410", rec.Code)
	}
}

func TestPermissionDeny(t *testing.T) {
	b := perm.New()
	h := Handler(state.NewStore(), "en", nil, nil, WithPermissions(b, 5*time.Second))
	res := postPermission(h, permBody)
	if err := b.Decide(waitPending(t, b).ID, "deny"); err != nil {
		t.Fatal(err)
	}
	if got := <-res; !strings.Contains(got.Body.String(), `"behavior":"deny"`) {
		t.Fatalf("answer %s", got.Body.String())
	}
}

func TestPermissionFallsBack(t *testing.T) {
	// No answer in time: 204 and no body, so Claude Code asks in the terminal.
	h := Handler(state.NewStore(), "en", nil, nil, WithPermissions(perm.New(), 30*time.Millisecond))
	if got := <-postPermission(h, permBody); got.Code != http.StatusNoContent || got.Body.Len() != 0 {
		t.Fatalf("timeout: %d %q", got.Code, got.Body.String())
	}
	// Dock not enabled at all.
	h = Handler(state.NewStore(), "en", nil, nil)
	if got := <-postPermission(h, permBody); got.Code != http.StatusNoContent {
		t.Fatalf("no broker: %d", got.Code)
	}
	// Bad payload.
	h = Handler(state.NewStore(), "en", nil, nil, WithPermissions(perm.New(), time.Second))
	if got := <-postPermission(h, `{}`); got.Code != http.StatusBadRequest {
		t.Fatalf("bad payload: %d", got.Code)
	}
}

func TestPermissionCancelledByTerminal(t *testing.T) {
	b := perm.New()
	h := Handler(state.NewStore(), "en", nil, nil, WithPermissions(b, 5*time.Second))
	res := postPermission(h, permBody)
	waitPending(t, b)
	// A PostToolUse of another tool must not cancel it...
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/event?host=vps", strings.NewReader(`{"session_id":"s1","hook_event_name":"PostToolUse"}`)))
	time.Sleep(30 * time.Millisecond)
	if len(b.List()) != 1 {
		t.Fatal("PostToolUse cancelled the request")
	}
	// ...but the session moving on (here: Stop) does.
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/event?host=vps", strings.NewReader(`{"session_id":"s1","hook_event_name":"Stop"}`)))
	if got := <-res; got.Code != http.StatusNoContent {
		t.Fatalf("cancelled request answered %d", got.Code)
	}
}

const askBody = `{"session_id":"q1","cwd":"/w/shop","hook_event_name":"PreToolUse","tool_name":"AskUserQuestion",
"tool_input":{"questions":[{"question":"Which framework?","header":"Framework","options":[{"label":"React","description":"UI"},{"label":"Vue","description":"UI 2"}],"multiSelect":false}]}}`

func TestQuestionAnswerFlow(t *testing.T) {
	store, b := state.NewStore(), perm.New()
	h := Handler(store, "en", nil, nil, WithPermissions(b, 5*time.Second))
	ui := UIHandler(b)
	res := postPermission(h, askBody)
	req := waitPending(t, b)
	if req.Kind != "question" || len(req.Questions) != 1 || req.Questions[0].Options[1].Label != "Vue" {
		t.Fatalf("pending %+v", req)
	}
	post := func(path, body string) int {
		rec := httptest.NewRecorder()
		ui.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, path, strings.NewReader(body)))
		return rec.Code
	}
	if c := post("/ui/permissions/answer", `{"ID":"`+req.ID+`","Answers":{}}`); c != http.StatusBadRequest {
		t.Fatalf("empty answer = %d, want 400", c)
	}
	// Free text, not one of the options, with unicode.
	if c := post("/ui/permissions/answer", `{"ID":"`+req.ID+`","Answers":{"Which framework?":"Svelte, nhé"}}`); c != http.StatusNoContent {
		t.Fatalf("answer = %d", c)
	}
	got := <-res
	var out struct {
		Hook struct {
			Updated struct {
				Questions []any             `json:"questions"`
				Answers   map[string]string `json:"answers"`
			} `json:"updatedInput"`
			PD string `json:"permissionDecision"`
		} `json:"hookSpecificOutput"`
	}
	if err := json.Unmarshal(got.Body.Bytes(), &out); err != nil || out.Hook.PD != "allow" ||
		out.Hook.Updated.Answers["Which framework?"] != "Svelte, nhé" || len(out.Hook.Updated.Questions) != 1 {
		t.Fatalf("PreToolUse reply %v: %s", err, got.Body.String())
	}
}

func TestQuestionViaPermissionRequestAndSkip(t *testing.T) {
	b := perm.New()
	h := Handler(state.NewStore(), "en", nil, nil, WithPermissions(b, 5*time.Second))
	res := postPermission(h, strings.Replace(askBody, "PreToolUse", "PermissionRequest", 1))
	req := waitPending(t, b)
	if err := b.Answer(req.ID, map[string]string{"Which framework?": "React"}); err != nil {
		t.Fatal(err)
	}
	if body := (<-res).Body.String(); !strings.Contains(body, `"decision":{"behavior":"allow","updatedInput"`) || !strings.Contains(body, `"answers":{"Which framework?":"React"}`) {
		t.Fatalf("PermissionRequest reply %s", body)
	}
	res = postPermission(h, askBody)
	req = waitPending(t, b)
	_ = b.Decide(req.ID, "skip")
	if got := <-res; got.Code != http.StatusNoContent {
		t.Fatalf("skip = %d, want 204 (terminal asks)", got.Code)
	}
}

func TestStateReportsMissingHooks(t *testing.T) {
	h := Handler(state.NewStore(), "en", nil, nil, WithHooks(func() []HookGap { return []HookGap{{Host: "vps", Missing: []string{"PreToolUse"}}} }))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/state", nil))
	if !strings.Contains(rec.Body.String(), `"hooks":[{"host":"vps","missing":["PreToolUse"]}]`) {
		t.Fatal(rec.Body.String())
	}
}

func TestCodexAgent(t *testing.T) {
	store := state.NewStore()
	b := perm.New()
	h := Handler(store, "en", nil, nil, WithPermissions(b, time.Second))
	post := func(url, body string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, url, strings.NewReader(body)))
		return rec
	}
	post("/event?host=h&agent=codex", `{"session_id":"c1","cwd":"/w/api","hook_event_name":"UserPromptSubmit"}`)
	post("/event?host=h", `{"session_id":"k1","cwd":"/w/web","hook_event_name":"UserPromptSubmit"}`)
	got := map[string]string{}
	for _, s := range store.Snapshot().Sessions {
		got[s.ID] = s.Agent
	}
	if got["c1"] != "codex" || got["k1"] != "claude" {
		t.Fatalf("agents %v", got)
	}
	go func() {
		for len(b.List()) == 0 {
			time.Sleep(5 * time.Millisecond)
		}
		b.Decide(b.List()[0].ID, "allow")
	}()
	rec := post("/permission?host=h&agent=codex", `{"session_id":"c1","cwd":"/w/api","hook_event_name":"PermissionRequest","tool_name":"Bash","tool_input":{"command":"ls"}}`)
	if !strings.Contains(rec.Body.String(), `"behavior":"allow"`) || strings.Contains(rec.Body.String(), "updated") {
		t.Fatalf("reply %q", rec.Body.String())
	}
}

func TestMoodSettings(t *testing.T) {
	cur := config.Settings{}.Normalize()
	win := &WindowOps{
		Settings:    func() (string, config.Settings) { return "en", cur },
		SetSettings: func(s config.Settings) { cur = s.Normalize() },
		Remind:      func() Reminder { return Reminder{Seq: 2, Kind: "lunch", Title: "t", Sub: "s"} },
	}
	h := Handler(state.NewStore(), "en", win, nil)
	post := func(body string) int {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/settings", strings.NewReader(body)))
		return rec.Code
	}
	if c := post(`{"Hungry":60,"Doze":-1,"Lunch":"off","Leave":"18:00","HideCost":true}`); c != 204 {
		t.Fatalf("status %d", c)
	}
	if cur.HungryMin() != 60 || cur.DozeMin() != 0 || cur.LunchAt() != "" || cur.LeaveAt() != "18:00" || !cur.HideCost {
		t.Fatalf("settings %+v", cur)
	}
	for _, bad := range []string{`{"Hungry":7}`, `{"Doze":99}`, `{"Lunch":"noon"}`} {
		if c := post(bad); c != 400 {
			t.Errorf("%s: status %d, want 400", bad, c)
		}
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/state", nil))
	var got struct {
		Moods  Moods    `json:"moods"`
		Remind Reminder `json:"remind"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Moods.Hungry != 60 || got.Moods.Doze != 0 || got.Moods.Lunch || !got.Moods.Leave || got.Moods.Cost || got.Remind.Seq != 2 {
		t.Fatalf("state %+v", got)
	}
}

func postJSON(h http.Handler, url, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, url, strings.NewReader(body)))
	return rec
}

// The real whip: a hit while the session works makes the next PostToolUse reply with additionalContext, once.
func TestRealWhipSendsHurryOnPostToolUse(t *testing.T) {
	store := state.NewStore()
	set := config.Settings{RealWhip: true}
	win := &WindowOps{Settings: func() (string, config.Settings) { return "en", set }}
	h := Handler(store, "en", win, nil, WithWhip(whip.New()))
	postJSON(h, "/event?host=vps", `{"session_id":"s1","cwd":"/w/api","hook_event_name":"UserPromptSubmit"}`)

	if rec := postJSON(h, "/api/whip", `{}`); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"hurry":1`) {
		t.Fatalf("whip: %d %s", rec.Code, rec.Body)
	}
	rec := postJSON(h, "/event?host=vps", `{"session_id":"s1","hook_event_name":"PostToolUse","tool_name":"Read"}`)
	var out struct {
		H struct{ HookEventName, AdditionalContext string } `json:"hookSpecificOutput"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil || out.H.HookEventName != "PostToolUse" ||
		!strings.Contains(out.H.AdditionalContext, "Hurry 1/3") || !strings.Contains(out.H.AdditionalContext, "Never skip") {
		t.Fatalf("PostToolUse reply: %d %s", rec.Code, rec.Body)
	}
	if rec := postJSON(h, "/event?host=vps", `{"session_id":"s1","hook_event_name":"PostToolUse","tool_name":"Read"}`); rec.Code != http.StatusNoContent {
		t.Fatalf("second PostToolUse must be silent: %d", rec.Code)
	}
	st := httptest.NewRecorder()
	h.ServeHTTP(st, httptest.NewRequest(http.MethodGet, "/api/state", nil))
	if !strings.Contains(st.Body.String(), `"whip":{"seq":1,"level":1`) {
		t.Fatalf("state: %s", st.Body)
	}
	postJSON(h, "/event?host=vps", `{"session_id":"s1","hook_event_name":"Stop"}`) // turn ends: Hurry resets
	postJSON(h, "/event?host=vps", `{"session_id":"s1","hook_event_name":"UserPromptSubmit"}`)
	if rec := postJSON(h, "/event?host=vps", `{"session_id":"s1","hook_event_name":"PostToolUse","tool_name":"Read"}`); rec.Code != http.StatusNoContent {
		t.Fatalf("after reset: %d %s", rec.Code, rec.Body)
	}
}

// With the real whip off (the default) the whip is only an effect: nothing is ever sent to the agent.
func TestFakeWhipSendsNothing(t *testing.T) {
	store := state.NewStore()
	win := &WindowOps{Settings: func() (string, config.Settings) { return "en", config.Settings{} }}
	h := Handler(store, "en", win, nil, WithWhip(whip.New()))
	postJSON(h, "/event?host=vps", `{"session_id":"s1","hook_event_name":"UserPromptSubmit"}`)
	if rec := postJSON(h, "/api/whip", `{}`); !strings.Contains(rec.Body.String(), `"hurry":0`) {
		t.Fatalf("whip: %s", rec.Body)
	}
	if rec := postJSON(h, "/event?host=vps", `{"session_id":"s1","hook_event_name":"PostToolUse"}`); rec.Code != http.StatusNoContent {
		t.Fatalf("fake whip leaked: %d %s", rec.Code, rec.Body)
	}
}

// An idle session or a Codex one is never hurried, and the setting can be switched through /api/settings.
func TestWhipTargetsAndSetting(t *testing.T) {
	store := state.NewStore()
	cur := config.Settings{RealWhip: true}
	win := &WindowOps{Settings: func() (string, config.Settings) { return "en", cur }, SetSettings: func(s config.Settings) { cur = s }}
	h := Handler(store, "en", win, nil, WithWhip(whip.New()))
	postJSON(h, "/event?host=vps", `{"session_id":"s1","hook_event_name":"SessionStart"}`)
	postJSON(h, "/event?host=vps&agent=codex", `{"session_id":"c1","hook_event_name":"UserPromptSubmit"}`)
	if rec := postJSON(h, "/api/whip", `{}`); !strings.Contains(rec.Body.String(), `"hurry":0`) {
		t.Fatalf("idle/codex hurried: %s", rec.Body)
	}
	if rec := postJSON(h, "/api/settings", `{"RealWhip":false}`); rec.Code != http.StatusNoContent || cur.RealWhip {
		t.Fatalf("settings: %d %+v", rec.Code, cur)
	}
}

func replySettings(wait int, tpl ...string) *WindowOps {
	st := config.Settings{ReplyWait: wait, ReplyTemplates: tpl}
	return &WindowOps{
		Settings:    func() (string, config.Settings) { return "en", st },
		SetSettings: func(s config.Settings) { st = s },
	}
}

// A Stop with reply cards on waits for a tap; the tap answers the hook with decision "block" and the template text.
func TestStopReplyTap(t *testing.T) {
	b := perm.New()
	h := Handler(state.NewStore(), "en", replySettings(15, "LGTM | looks good", "Ship it"), nil, WithPermissions(b, time.Minute))
	ui := UIHandler(b)
	done := make(chan *httptest.ResponseRecorder, 1)
	go func() {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/event?host=vps",
			strings.NewReader(`{"session_id":"s1","cwd":"/w/api","hook_event_name":"Stop","last_assistant_message":"Done. Tests pass."}`)))
		done <- rec
	}()
	var card perm.Request
	for i := 0; i < 200 && card.ID == ""; i++ {
		if l := b.List(); len(l) > 0 {
			card = l[0]
		}
		time.Sleep(5 * time.Millisecond)
	}
	if card.Kind != "reply" || len(card.Replies) != 2 || card.Replies[0] != "LGTM" || card.Name != "api" || card.Summary == "" {
		t.Fatalf("card %+v", card)
	}
	if bs, _ := json.Marshal(card); strings.Contains(string(bs), "looks good") {
		t.Fatalf("reply texts must not be sent to the page: %s", bs)
	}
	rec := httptest.NewRecorder()
	ui.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/ui/permissions/decide", strings.NewReader(`{"ID":"`+card.ID+`","Choice":"r0"}`)))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("decide = %d %s", rec.Code, rec.Body)
	}
	got := <-done
	var out struct{ Decision, Reason string }
	if err := json.Unmarshal(got.Body.Bytes(), &out); err != nil || out.Decision != "block" || out.Reason != perm.ReplyPrefix+"looks good" {
		t.Fatalf("hook answer %d %s (%v)", got.Code, got.Body, err)
	}
}

// Dismissing the card, or reply cards being off, is a normal stop: 204 and nothing for the hook to print.
func TestStopReplySkipAndOff(t *testing.T) {
	b := perm.New()
	h := Handler(state.NewStore(), "en", replySettings(15), nil, WithPermissions(b, time.Minute))
	done := make(chan *httptest.ResponseRecorder, 1)
	go func() {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/event", strings.NewReader(`{"session_id":"s1","hook_event_name":"Stop"}`)))
		done <- rec
	}()
	for i := 0; i < 200 && len(b.List()) == 0; i++ {
		time.Sleep(5 * time.Millisecond)
	}
	l := b.List()
	if len(l) != 1 || len(l[0].Replies) != len(config.DefaultReplies) { // no templates of their own: the defaults
		t.Fatalf("cards %+v", l)
	}
	if err := b.Decide(l[0].ID, "skip"); err != nil {
		t.Fatal(err)
	}
	if rec := <-done; rec.Code != http.StatusNoContent || rec.Body.Len() != 0 {
		t.Fatalf("skip: %d %q", rec.Code, rec.Body)
	}
	// Off: no wait at all.
	h = Handler(state.NewStore(), "en", replySettings(-1), nil, WithPermissions(b, time.Minute))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/event", strings.NewReader(`{"session_id":"s2","hook_event_name":"Stop"}`)))
	if rec.Code != http.StatusNoContent || len(b.List()) != 0 {
		t.Fatalf("off: %d %v", rec.Code, b.List())
	}
}

// A new prompt in the terminal while the card waits makes the card stale.
func TestStopReplyCancelledByPrompt(t *testing.T) {
	b := perm.New()
	h := Handler(state.NewStore(), "en", replySettings(15), nil, WithPermissions(b, time.Minute))
	done := make(chan int, 1)
	go func() {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/event", strings.NewReader(`{"session_id":"s1","hook_event_name":"Stop"}`)))
		done <- rec.Code
	}()
	for i := 0; i < 200 && len(b.List()) == 0; i++ {
		time.Sleep(5 * time.Millisecond)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/event", strings.NewReader(`{"session_id":"s1","hook_event_name":"UserPromptSubmit"}`)))
	if code := <-done; code != http.StatusNoContent || len(b.List()) != 0 {
		t.Fatalf("code %d, cards %v", code, b.List())
	}
}

func TestSettingsReplyFields(t *testing.T) {
	var saved config.Settings
	win := &WindowOps{
		Settings:    func() (string, config.Settings) { return "en", saved },
		SetSettings: func(s config.Settings) { saved = s },
	}
	h := Handler(state.NewStore(), "en", win, nil)
	post := func(body string) int {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/settings", strings.NewReader(body)))
		return rec.Code
	}
	if c := post(`{"ReplyWait":60,"ReplyTemplates":["A | do a","B"]}`); c != http.StatusNoContent || saved.ReplyWait != 60 || len(saved.ReplyTemplates) != 2 {
		t.Fatalf("code %d saved %+v", c, saved)
	}
	if post(`{"ReplyWait":7}`) != http.StatusBadRequest || post(`{"ReplyTemplates":["1","2","3","4","5","6","7"]}`) != http.StatusBadRequest {
		t.Fatal("bad values accepted")
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/state", nil))
	var st struct{ Moods Moods }
	if err := json.Unmarshal(rec.Body.Bytes(), &st); err != nil || st.Moods.ReplyWait != 60 || len(st.Moods.ReplyTemplates) != 2 {
		t.Fatalf("state %s (%v)", rec.Body, err)
	}
}

func TestQuotaEndpoint(t *testing.T) {
	store := state.NewStore()
	h := Handler(store, "en", nil, nil)
	resets := time.Now().Add(time.Hour).Unix()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/quota?host=vm", strings.NewReader(
		`{"rate_limits":{"five_hour":{"used_percentage":80,"resets_at":`+strconv.FormatInt(resets, 10)+`}}}`)))
	if rec.Code != http.StatusNoContent {
		t.Fatal(rec.Code)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/state", nil))
	var st struct{ Quota *state.Quota }
	if err := json.Unmarshal(rec.Body.Bytes(), &st); err != nil || st.Quota == nil || st.Quota.FiveHour.Used != 80 {
		t.Fatalf("%s %v", rec.Body, err)
	}
}

func TestSettingsCareFields(t *testing.T) {
	var saved config.Settings
	win := &WindowOps{Settings: func() (string, config.Settings) { return "en", saved }, SetSettings: func(s config.Settings) { saved = s }}
	h := Handler(state.NewStore(), "en", win, nil)
	post := func(body string) int {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/settings", strings.NewReader(body)))
		return rec.Code
	}
	if c := post(`{"LowQuota":50,"Break":-1,"Water":30}`); c != http.StatusNoContent || saved.LowQuotaPct() != 50 || saved.BreakMin() != 0 || saved.WaterMin() != 30 {
		t.Fatalf("%d %+v", c, saved)
	}
	if post(`{"Break":77}`) != http.StatusBadRequest {
		t.Fatal("bad break accepted")
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/state", nil))
	var st struct{ Moods Moods }
	json.Unmarshal(rec.Body.Bytes(), &st)
	if st.Moods.LowQuota != 50 || st.Moods.Break != 0 || st.Moods.Water != 30 {
		t.Fatalf("%+v", st.Moods)
	}
}

func TestUIQuit(t *testing.T) {
	done := make(chan struct{})
	ui := UIHandler(perm.New(), WithQuit(func() { close(done) }))
	rec := httptest.NewRecorder()
	ui.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/ui/quit", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET = %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	ui.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/ui/quit", nil))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("POST = %d", rec.Code)
	}
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("quit was not called")
	}
}

// The hook listener (reachable from remote machines) and a dock built without WithQuit must not quit.
func TestQuitNotOnHookPort(t *testing.T) {
	h := Handler(state.NewStore(), "en", nil, nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/ui/quit", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("hook port answered /ui/quit with %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	UIHandler(perm.New()).ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/ui/quit", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("no quit hook but got %d", rec.Code)
	}
}
