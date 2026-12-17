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

// Handler returns the API handler backed by store. lang ("vi" or "en") is reported to the frontend. resize (optional) is called
// by POST /api/window when the frontend wants a different window size.
func Handler(store *state.Store, lang string, resize func(w, h int), tunnels func() []tunnel.Status) http.Handler {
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
		_ = json.NewEncoder(w).Encode(struct {
			state.Snapshot
			Lang    string          `json:"lang"`
			Tunnels []tunnel.Status `json:"tunnels"`
		}{store.Snapshot(), lang, ts})
	})
	mux.HandleFunc("/api/window", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || resize == nil {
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
		resize(req.W, req.H)
		w.WriteHeader(http.StatusNoContent)
	})
	return mux
}
