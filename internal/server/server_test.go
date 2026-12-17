package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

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
