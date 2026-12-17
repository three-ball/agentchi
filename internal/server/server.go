// Package server exposes the HTTP API used by hooks (POST /event) and by the
// frontend (GET /api/state).
package server

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/three-ball/agentchi/internal/config"
	"github.com/three-ball/agentchi/internal/hook"
	"github.com/three-ball/agentchi/internal/perm"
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

	Settings    func() (lang string, s config.Settings) // language in use and the saved choices, reported by GET /api/state
	SetSettings func(config.Settings)                   // POST /api/settings
	MenuSeq     func() int                              // changes whenever the tray asks the pet to open its settings
}

// Option customises Handler.
type Option func(*options)

// HookGap lists the Agentchi hooks a machine lacks (Host "local" is this one).
type HookGap struct {
	Host    string   `json:"host"`
	Agent   string   `json:"agent,omitempty"` // "codex"; empty is Claude Code
	Missing []string `json:"missing"`
}

type options struct {
	hooks   func() []HookGap
	broker  *perm.Broker
	timeout time.Duration
}

// DefaultPermTimeout is how long POST /permission waits for an answer before it lets Claude Code ask in the terminal.
// The installed hook's own timeout (install.PermissionTimeout) is a little longer.
const DefaultPermTimeout = 110 * time.Second

// WithPermissions enables POST /permission: the PermissionRequest hook blocks there until the user decides in the dock
// (via UIHandler), timeout passes, or the hook goes away. A zero timeout means DefaultPermTimeout.
func WithPermissions(b *perm.Broker, timeout time.Duration) Option {
	return func(o *options) { o.broker, o.timeout = b, timeout }
}

// WithHooks reports, in GET /api/state, which machines lack hooks so the dock can ask to run `agentchi hooks install`.
func WithHooks(fn func() []HookGap) Option { return func(o *options) { o.hooks = fn } }

// Handler returns the API handler backed by store. lang ("vi" or "en") is reported to the frontend. win (optional)
// serves POST /api/window and POST /api/shape.
func Handler(store *state.Store, lang string, win *WindowOps, tunnels func() []tunnel.Status, opts ...Option) http.Handler {
	var o options
	for _, f := range opts {
		f(&o)
	}
	if o.timeout <= 0 {
		o.timeout = DefaultPermTimeout
	}
	if win == nil {
		win = &WindowOps{}
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/event", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST only", http.StatusMethodNotAllowed)
			return
		}
		host, agent := hostAgent(r)
		e, err := hook.Parse(r.Body, host, agent)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		store.Apply(e)
		// The terminal moved on, so a request still waiting in the dock is stale. (PostToolUse does not count:
		// another tool of the same turn can finish while this one waits.)
		if o.broker != nil {
			switch e.Hook {
			case "UserPromptSubmit", "Stop", "StopFailure", "SessionStart", "SessionEnd":
				o.broker.CancelSession(e.Host, e.SessionID)
			}
		}
		w.WriteHeader(http.StatusNoContent)
	})
	// POST /permission: the PermissionRequest hook. The answer is the JSON Claude Code expects on stdout; 204 (no
	// body) means "no decision", and Claude Code then shows its own prompt as usual.
	mux.HandleFunc("/permission", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST only", http.StatusMethodNotAllowed)
			return
		}
		if o.broker == nil {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		host, agent := hostAgent(r)
		p, err := perm.Parse(r.Body, host, agent)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		name := p.Request.Name
		store.Apply(state.Event{SessionID: p.SessionID, Host: host, Agent: agent, CWD: p.CWD, Name: name, Status: state.Need, Message: "permission: " + p.Request.Tool})
		d, out := o.broker.Wait(p.Request, o.timeout, r.Context().Done())
		if out != perm.Decided || d.Skip {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		store.Apply(state.Event{SessionID: p.SessionID, Host: host, Status: state.Working})
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(perm.Reply(p.Request, d))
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
		menu := 0
		if win.MenuSeq != nil {
			menu = win.MenuSeq()
		}
		cur, scale, theme, sound := lang, config.DefaultScale, config.DefaultTheme, config.DefaultSound
		if win.Settings != nil {
			var st config.Settings
			cur, st = win.Settings()
			scale, theme, sound = st.Scale, st.Theme, st.Sound
		}
		gaps := []HookGap{}
		if o.hooks != nil {
			gaps = append(gaps, o.hooks()...)
		}
		_ = json.NewEncoder(w).Encode(struct {
			state.Snapshot
			Lang    string          `json:"lang"`
			Scale   int             `json:"scale"`
			Theme   string          `json:"theme"`
			Sound   string          `json:"sound"`
			Tunnels []tunnel.Status `json:"tunnels"`
			Flip    Flips           `json:"flip"`
			Menu    int             `json:"menu"`
			Hooks   []HookGap       `json:"hooks"`
		}{store.Snapshot(), cur, scale, theme, sound, ts, fl, menu, gaps})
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
	mux.HandleFunc("/api/settings", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || win.Settings == nil || win.SetSettings == nil {
			http.Error(w, "not available", http.StatusMethodNotAllowed)
			return
		}
		var req struct {
			Lang  *string
			Scale *int
			Theme *string
			Sound *string
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<10)).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		_, cur := win.Settings()
		if req.Lang != nil {
			if *req.Lang != "vi" && *req.Lang != "en" && *req.Lang != "" {
				http.Error(w, "unknown language", http.StatusBadRequest)
				return
			}
			cur.Lang = *req.Lang
		}
		if req.Scale != nil {
			if *req.Scale < config.MinScale || *req.Scale > config.MaxScale {
				http.Error(w, "scale must be 2 to 6", http.StatusBadRequest)
				return
			}
			cur.Scale = *req.Scale
		}
		if req.Theme != nil {
			if !config.ValidTheme(*req.Theme) {
				http.Error(w, "unknown theme", http.StatusBadRequest)
				return
			}
			cur.Theme = *req.Theme
		}
		if req.Sound != nil {
			if !config.ValidSound(*req.Sound) {
				http.Error(w, "unknown sound level", http.StatusBadRequest)
				return
			}
			cur.Sound = *req.Sound
		}
		win.SetSettings(cur)
		w.WriteHeader(http.StatusNoContent)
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

// UIHandler serves the dock's own view of the permission requests: GET /ui/permissions and
// POST /ui/permissions/decide. Mount it only where the webview can reach it, never on the hook listener,
// because the hook port can be reached from remote machines through the SSH tunnels and they must not
// be able to answer requests.
func UIHandler(b *perm.Broker) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/ui/permissions", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		list := b.List()
		if list == nil {
			list = []perm.Request{}
		}
		_ = json.NewEncoder(w).Encode(list)
	})
	mux.HandleFunc("/ui/permissions/decide", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST only", http.StatusMethodNotAllowed)
			return
		}
		var req struct{ ID, Choice string }
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<10)).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		reply(w, b.Decide(req.ID, req.Choice))
	})
	// POST /ui/permissions/answer {ID, Answers: {question: answer}}: the reply to an AskUserQuestion card.
	mux.HandleFunc("/ui/permissions/answer", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST only", http.StatusMethodNotAllowed)
			return
		}
		var req struct {
			ID      string
			Answers map[string]string
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		reply(w, b.Answer(req.ID, req.Answers))
	})
	return mux
}

// hostAgent reads ?host= (default "local") and ?agent= ("codex"; anything else is Claude Code) of a hook request.
func hostAgent(r *http.Request) (host, agent string) {
	host, agent = r.URL.Query().Get("host"), "claude"
	if host == "" {
		host = "local"
	}
	if r.URL.Query().Get("agent") == "codex" {
		agent = "codex"
	}
	return
}

func reply(w http.ResponseWriter, err error) {
	switch err {
	case nil:
		w.WriteHeader(http.StatusNoContent)
	case perm.ErrUnknown:
		http.Error(w, err.Error(), http.StatusGone)
	default:
		http.Error(w, err.Error(), http.StatusBadRequest)
	}
}
