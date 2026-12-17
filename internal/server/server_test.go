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
	h := Handler(state.NewStore(), "en", func(w, h int) { gw, gh = w, h }, nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/window", strings.NewReader(`{"W":400,"H":300}`)))
	if rec.Code != http.StatusNoContent || gw != 400 || gh != 300 {
		t.Fatalf("code=%d size=%dx%d", rec.Code, gw, gh)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/window", strings.NewReader(`{"W":5,"H":300}`)))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("tiny size code=%d, want 400", rec.Code)
	}
}
