package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/three-ball/agentchi/internal/config"
	"github.com/three-ball/agentchi/internal/state"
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
	if c := post(`{"Scale":7}`); c != http.StatusBadRequest || cur.Scale != 4 {
		t.Fatalf("bad scale: code=%d cur=%+v", c, cur)
	}
	if c := post(`{"Lang":"fr"}`); c != http.StatusBadRequest || cur.Lang != "vi" {
		t.Fatalf("bad lang: code=%d cur=%+v", c, cur)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/state", nil))
	var st struct {
		Lang  string
		Scale int
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &st); err != nil || st.Lang != "vi" || st.Scale != 4 {
		t.Fatalf("state: %+v (%v)", st, err)
	}
}
