// Package server exposes the HTTP API used by hooks (POST /event) and by the
// frontend (GET /api/state).
package server

import (
	"encoding/json"
	"net/http"

	"github.com/three-ball/agentchi/internal/hook"
	"github.com/three-ball/agentchi/internal/state"
	"github.com/three-ball/agentchi/internal/tunnel"
)

// Flips says which way the window grows from the pet: normally up and to the
// left, but down and/or to the right when the pet sits near a screen edge.
type Flips struct {
	X bool `json:"x"`
	Y bool `json:"y"`
}

// Rect is a part of the page, in CSS pixels from the window's top-left corner.
type Rect struct{ X, Y, W, H int }

// WindowOps lets the frontend control its own window. Every field may be nil.
type WindowOps struct {
	Resize func(w, h int) Flips     // POST /api/window: resize around the pet, reports the growth direction
	Flips  func() Flips             // current direction, reported by GET /api/state
	Shape  func(rects []Rect) error // POST /api/shape: only these parts of the window take mouse input
}

// Handler returns the API handler backed by store. lang ("vi" or "en") is reported to the frontend. win (optional)
// serves POST /api/window and POST /api/shape.
func Handler(store *state.Store, lang string, win *WindowOps, tunnels func() []tunnel.Status) http.Handler {
	if win == nil {
		win = &WindowOps{}
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/event", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST only", http.StatusMethodNotAllowed)
			return
		}
		host := r.URL.Query().Get("host")
		if host == "" {
			host = "local"
		}
		e, err := hook.ParseClaude(r.Body, host)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		store.Apply(e)
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("/api/state", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		var ts []tunnel.Status
		if tunnels != nil {
			ts = tunnels()
		}
		var fl Flips
		if win.Flips != nil {
			fl = win.Flips()
		}
		_ = json.NewEncoder(w).Encode(struct {
			state.Snapshot
			Lang    string          `json:"lang"`
			Tunnels []tunnel.Status `json:"tunnels"`
			Flip    Flips           `json:"flip"`
		}{store.Snapshot(), lang, ts, fl})
	})
	mux.HandleFunc("/api/window", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || win.Resize == nil {
			http.Error(w, "not available", http.StatusMethodNotAllowed)
			return
		}
		var req struct{ W, H int }
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<10)).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if req.W < 64 || req.H < 64 || req.W > 2000 || req.H > 2000 {
			http.Error(w, "size out of range", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(win.Resize(req.W, req.H))
	})
	mux.HandleFunc("/api/shape", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || win.Shape == nil {
			http.Error(w, "not available", http.StatusMethodNotAllowed)
			return
		}
		var req struct{ Rects []Rect }
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<12)).Decode(&req); err != nil || len(req.Rects) > 16 {
			http.Error(w, "bad rectangles", http.StatusBadRequest)
			return
		}
		if err := win.Shape(req.Rects); err != nil {
			http.Error(w, err.Error(), http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	return mux
}
