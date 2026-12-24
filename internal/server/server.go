// Package server exposes the HTTP API used by hooks (POST /event) and by the
// frontend (GET /api/state).
package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"time"

	"github.com/three-ball/agentchi/internal/config"
	"github.com/three-ball/agentchi/internal/diag"
	"github.com/three-ball/agentchi/internal/hook"
	"github.com/three-ball/agentchi/internal/perm"
	"github.com/three-ball/agentchi/internal/state"
	"github.com/three-ball/agentchi/internal/sysload"
	"github.com/three-ball/agentchi/internal/tunnel"
	"github.com/three-ball/agentchi/internal/whip"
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
	// PageScale is told the page's devicePixelRatio and viewport (sent with both posts). Where that ratio differs from
	// the window's own scale (Windows: display scale or text size), sizes in CSS px have to be converted.
	PageScale func(dpr float64, vw, vh int)

	Settings    func() (lang string, s config.Settings) // language in use and the saved choices, reported by GET /api/state
	SetSettings func(config.Settings)                   // POST /api/settings
	MenuSeq     func() int                              // changes whenever the tray asks the pet to open its settings
	Remind      func() Reminder                         // the latest meal / leave reminder, reported by GET /api/state
	Load        func() sysload.Status                   // whether the machine is overloaded, reported by GET /api/state
}

// Reminder is a lunch or leave reminder the dock shows as a toast. Seq grows with every new one.
type Reminder struct {
	Seq   int    `json:"seq"`
	Kind  string `json:"kind,omitempty"` // "lunch" or "leave"
	Title string `json:"title,omitempty"`
	Sub   string `json:"sub,omitempty"`
}

// Moods is what the frontend needs from the settings to decide how the pet looks.
type Moods struct {
	Hungry    int    `json:"hungry"` // idle minutes before hunger, 0 = off
	Doze      int    `json:"doze"`   // minutes of a working turn before dozing, 0 = off
	Lunch     bool   `json:"lunch"`
	Leave     bool   `json:"leave"`
	Cost      bool   `json:"cost"`
	TestToast bool   `json:"testToast"`
	LunchAt   string `json:"lunchAt,omitempty"`
	LeaveAt   string `json:"leaveAt,omitempty"` // "HH:MM": the end of the working day (Mochi is not hungry after it)

	LowQuota int  `json:"lowQuota"` // remind at this percent of quota left, 0 = off
	Break    int  `json:"break"`    // minutes of continuous work before the stretch reminder, 0 = off
	Water    int  `json:"water"`    // minutes between drink-water reminders, 0 = off
	Updates  bool `json:"updates"`  // ask GitHub for newer releases
	Debug    bool `json:"debug"`    // debug logging is on

	Overload int `json:"overload"` // alert at this percent of RAM or CPU used, 0 = off
	Night    int `json:"night"`    // hour the night owl starts (0 to 23), -1 = off

}

// WhipInfo is the whip part of GET /api/state: whether the real whip is on, and the last Hurry the agent received
// (Seq changes with each delivery, so the dock shows one toast per delivery).
type WhipInfo struct {
	whip.Notice
	Real bool `json:"real"`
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
	whip    *whip.Whip
	diag    func() diag.Live
	titles  func(id string) string
}

// titled renames the Claude sessions of snap that have a known chat title. Snapshot returns copies, so the store
// keeps the folder name (notifications and window matching use that).
func titled(snap state.Snapshot, fn func(id string) string) state.Snapshot {
	if fn == nil {
		return snap
	}
	for i, s := range snap.Sessions {
		if s.Agent != "claude" {
			continue
		}
		if t := fn(s.ID); t != "" {
			snap.Sessions[i].Name = t
		}
	}
	return snap
}

// WithTitles names Claude sessions in GET /api/state by the title fn knows for their id ("" keeps the folder name).
func WithTitles(fn func(id string) string) Option { return func(o *options) { o.titles = fn } }

// DefaultPermTimeout is how long POST /permission waits for an answer before it lets Claude Code ask in the terminal.
// The installed hook's own timeout (install.PermissionTimeout) is a little longer.
const DefaultPermTimeout = 110 * time.Second

// WithPermissions enables POST /permission: the PermissionRequest hook blocks there until the user decides in the dock
// (via UIHandler), timeout passes, or the hook goes away. A zero timeout means DefaultPermTimeout.
func WithPermissions(b *perm.Broker, timeout time.Duration) Option {
	return func(o *options) { o.broker, o.timeout = b, timeout }
}

// WithWhip enables POST /api/whip, the Hurry the real whip sends in the reply to PostToolUse, and GET /api/state's whip.
func WithWhip(w *whip.Whip) Option { return func(o *options) { o.whip = w } }

// WithDiag serves GET /api/diag, the window facts and recent window events that `agentchi diagnose` prints.
func WithDiag(fn func() diag.Live) Option { return func(o *options) { o.diag = fn } }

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
		if errors.Is(err, hook.ErrIgnored) {
			w.WriteHeader(http.StatusNoContent)
			return
		}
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
		if o.whip != nil && agent == "claude" {
			key := e.Host + "/" + e.SessionID
			switch e.Hook {
			case "Stop", "StopFailure", "SessionEnd", "UserPromptSubmit": // the turn ended (or a new one began): Hurry starts over
				o.whip.Reset(key)
			case "PostToolUse": // the real whip: tell the agent through the context of its next tool result
				if text := o.whip.Take(key); text != "" {
					w.Header().Set("Content-Type", "application/json")
					_ = json.NewEncoder(w).Encode(map[string]any{"hookSpecificOutput": map[string]any{"hookEventName": "PostToolUse", "additionalContext": text}})
					return
				}
			}
		}
		w.WriteHeader(http.StatusNoContent)
	})
	// POST /quota: the status line of Claude Code (install.StatuslineCommand) posts its JSON here; only the rate limits
	// are read. They are the account's, so any host may report them.
	mux.HandleFunc("/quota", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST only", http.StatusMethodNotAllowed)
			return
		}
		q, ok := hook.ParseQuota(http.MaxBytesReader(w, r.Body, 1<<20))
		if ok {
			store.SetQuota(q)
		}
		w.WriteHeader(http.StatusNoContent)
	})
	// POST /api/whip: one hit of the whip. Body {"Session":"host/id"} aims at one session, empty at every working one.
	mux.HandleFunc("/api/whip", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || o.whip == nil {
			http.Error(w, "not available", http.StatusMethodNotAllowed)
			return
		}
		var req struct{ Session string }
		_ = json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<10)).Decode(&req)
		var keys []string
		for _, s := range store.Snapshot().Sessions {
			k := s.Host + "/" + s.ID
			if s.Status == state.Working && s.Agent == "claude" && (req.Session == "" || req.Session == k) {
				keys = append(keys, k)
			}
		}
		real := false
		if win.Settings != nil {
			_, st := win.Settings()
			real = st.RealWhip
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(o.whip.Hit(keys, real))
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
		var st config.Settings
		if win.Settings != nil {
			cur, st = win.Settings()
			scale, theme, sound = st.Scale, st.Theme, st.Sound
		}
		var rem Reminder
		if win.Remind != nil {
			rem = win.Remind()
		}
		moods := Moods{Hungry: st.HungryMin(), Doze: st.DozeMin(), Lunch: st.LunchAt() != "", Leave: st.LeaveAt() != "",
			Cost: !st.HideCost, TestToast: st.TestToast, LunchAt: st.LunchAt(), LeaveAt: st.LeaveAt(),
			LowQuota: st.LowQuotaPct(), Break: st.BreakMin(), Water: st.WaterMin(), Updates: !st.NoUpdateCheck, Debug: st.Debug,
			Overload: st.OverloadPct(), Night: st.NightFrom()}
		var load sysload.Status
		if win.Load != nil {
			load = win.Load()
		}
		wi := WhipInfo{Real: st.RealWhip}
		if o.whip != nil {
			wi.Notice = o.whip.LastNotice()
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
			Moods   Moods           `json:"moods"`
			Remind  Reminder        `json:"remind"`
			Whip    WhipInfo        `json:"whip"`
			Load    sysload.Status  `json:"load"`
		}{titled(store.Snapshot(), o.titles), cur, scale, theme, sound, ts, fl, menu, gaps, moods, rem, wi, load})
	})
	mux.HandleFunc("/api/diag", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || o.diag == nil {
			http.Error(w, "not available", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(o.diag())
	})
	mux.HandleFunc("/api/window", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || win.Resize == nil {
			http.Error(w, "not available", http.StatusMethodNotAllowed)
			return
		}
		var req struct {
			W, H   int
			DPR    float64
			VW, VH int
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<10)).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if req.W < 64 || req.H < 64 || req.W > 2000 || req.H > 2000 {
			http.Error(w, "size out of range", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		pageScale(win, req.DPR, req.VW, req.VH)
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

			Hungry, Doze        *int
			Lunch, Leave        *string
			HideCost, TestToast *bool
			RealWhip            *bool
			UpdateCheck, Debug  *bool
			LowQuota, Break     *int
			Water               *int
			Overload, Night     *int
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<12)).Decode(&req); err != nil {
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
		if req.Hungry != nil {
			if !slices.Contains(config.HungryChoices, *req.Hungry) {
				http.Error(w, "unknown hunger delay", http.StatusBadRequest)
				return
			}
			cur.Hungry = *req.Hungry
		}
		if req.Doze != nil {
			if !slices.Contains(config.DozeChoices, *req.Doze) {
				http.Error(w, "unknown doze delay", http.StatusBadRequest)
				return
			}
			cur.Doze = *req.Doze
		}
		for _, c := range []struct {
			in  *string
			out *string
		}{{req.Lunch, &cur.Lunch}, {req.Leave, &cur.Leave}} {
			if c.in == nil {
				continue
			}
			if *c.in != "off" && *c.in != "" && !config.ClockOK(*c.in) {
				http.Error(w, "time must be HH:MM or off", http.StatusBadRequest)
				return
			}
			*c.out = *c.in
		}
		for _, c := range []struct {
			in      *int
			out     *int
			choices []int
		}{{req.LowQuota, &cur.LowQuota, config.LowQuotaChoices}, {req.Break, &cur.Break, config.BreakChoices}, {req.Water, &cur.Water, config.WaterChoices}, {req.Overload, &cur.Overload, config.OverloadChoices}, {req.Night, &cur.Night, config.NightChoices}} {
			if c.in == nil {
				continue
			}
			if !slices.Contains(c.choices, *c.in) {
				http.Error(w, "unknown choice", http.StatusBadRequest)
				return
			}
			*c.out = *c.in
		}
		if req.HideCost != nil {
			cur.HideCost = *req.HideCost
		}
		if req.TestToast != nil {
			cur.TestToast = *req.TestToast
		}
		if req.RealWhip != nil {
			cur.RealWhip = *req.RealWhip
		}
		if req.Debug != nil {
			cur.Debug = *req.Debug
		}
		if req.UpdateCheck != nil {
			cur.NoUpdateCheck = !*req.UpdateCheck
		}
		win.SetSettings(cur)
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("/api/shape", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || win.Shape == nil {
			http.Error(w, "not available", http.StatusMethodNotAllowed)
			return
		}
		var req struct {
			Rects  []Rect
			DPR    float64
			VW, VH int
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<12)).Decode(&req); err != nil || len(req.Rects) > 16 {
			http.Error(w, "bad rectangles", http.StatusBadRequest)
			return
		}
		pageScale(win, req.DPR, req.VW, req.VH)
		if err := win.Shape(req.Rects); err != nil {
			http.Error(w, err.Error(), http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	return mux
}

func pageScale(win *WindowOps, dpr float64, vw, vh int) {
	if win.PageScale != nil && dpr >= 0.25 && dpr <= 8 {
		win.PageScale(dpr, vw, vh)
	}
}

type uiOpts struct {
	quit      func()
	autostart *Autostart
	jump      func(host, id string) (string, error)
	update    func() *Update
	openPage  func(url string) error
	version   *Version
	note      func(host, id, text string) bool
}

// Autostart reads and changes "start on login".
type Autostart struct {
	Get func() bool
	Set func(on bool) error
}

// Version is what the dock says about the running build.
type Version struct {
	Current string // "0.10.1", or "dev"
	Apt     bool   // the project's apt repository is set up, so apt can do the upgrade
	// Check asks GitHub now: the newer release, or nil when up to date. It is nil when this build never checks.
	Check func(ctx context.Context) (*Update, error)
}

// WithVersion adds the version to GET /ui/extras and enables POST /ui/update/check.
func WithVersion(v Version) UIOption { return func(o *uiOpts) { o.version = &v } }

// Update is a release newer than the running version.
type Update struct {
	Version string `json:"version"`
	URL     string `json:"url"`
	Deb     string `json:"deb,omitempty"`
}

// WithNotes enables POST /ui/note {host, id, text}: the note of a session, handed back when it finishes. It reports
// false for a session it does not know. Webview only: a remote machine must not write notes.
func WithNotes(set func(host, id, text string) bool) UIOption {
	return func(o *uiOpts) { o.note = set }
}

// UIOption customises UIHandler.
type UIOption func(*uiOpts)

// WithQuit enables POST /ui/quit, which calls quit (the app's shutdown).
func WithQuit(quit func()) UIOption { return func(o *uiOpts) { o.quit = quit } }

// WithAutostart enables GET /ui/extras' autostart flag and POST /ui/autostart {on}.
func WithAutostart(a Autostart) UIOption { return func(o *uiOpts) { o.autostart = &a } }

// WithJump enables POST /ui/jump {host, id}: jump raises the window of that session and says which kind it found
// ("desktop" or "terminal"), or returns an error (ErrNoWindow-like) when none was found.
func WithJump(jump func(host, id string) (string, error)) UIOption {
	return func(o *uiOpts) { o.jump = jump }
}

// WithUpdate enables GET /ui/extras' update (nil when up to date) and POST /ui/update/open, which hands the release
// page of that update, never an address from the request, to open.
func WithUpdate(latest func() *Update, open func(url string) error) UIOption {
	return func(o *uiOpts) { o.update, o.openPage = latest, open }
}

// UIHandler serves the dock's own view of the permission requests: GET /ui/permissions and
// POST /ui/permissions/decide. Mount it only where the webview can reach it, never on the hook listener,
// because the hook port can be reached from remote machines through the SSH tunnels and they must not
// be able to answer requests.
func UIHandler(b *perm.Broker, opts ...UIOption) http.Handler {
	mux := http.NewServeMux()
	var u uiOpts
	for _, o := range opts {
		o(&u)
	}
	// POST /ui/quit: the shutdown button. Webview only, like the rest of /ui/, so no remote machine can quit the dock.
	if u.quit != nil {
		mux.HandleFunc("/ui/quit", func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost {
				http.Error(w, "POST only", http.StatusMethodNotAllowed)
				return
			}
			w.WriteHeader(http.StatusNoContent)
			go u.quit() // after the reply, so the page sees it succeed
		})
	}
	// GET /ui/extras: the things only the dock window may see or change.
	mux.HandleFunc("/ui/extras", func(w http.ResponseWriter, r *http.Request) {
		out := struct {
			Autostart *bool   `json:"autostart,omitempty"`
			Update    *Update `json:"update,omitempty"`
			Jump      bool    `json:"jump"`
			Version   string  `json:"version,omitempty"`
			CanCheck  bool    `json:"canCheck"`
			Apt       bool    `json:"apt"`
		}{Jump: u.jump != nil}
		if v := u.version; v != nil {
			out.Version, out.CanCheck, out.Apt = v.Current, v.Check != nil, v.Apt
		}
		if u.autostart != nil {
			on := u.autostart.Get()
			out.Autostart = &on
		}
		if u.update != nil {
			out.Update = u.update()
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(out)
	})
	if u.autostart != nil {
		mux.HandleFunc("/ui/autostart", func(w http.ResponseWriter, r *http.Request) {
			var req struct{ On bool }
			if r.Method != http.MethodPost || json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<8)).Decode(&req) != nil {
				http.Error(w, "POST {on} only", http.StatusMethodNotAllowed)
				return
			}
			if err := u.autostart.Set(req.On); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			w.WriteHeader(http.StatusNoContent)
		})
	}
	if u.jump != nil {
		mux.HandleFunc("/ui/jump", func(w http.ResponseWriter, r *http.Request) {
			var req struct{ Host, ID string }
			if r.Method != http.MethodPost || json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<10)).Decode(&req) != nil {
				http.Error(w, "POST {host, id} only", http.StatusMethodNotAllowed)
				return
			}
			kind, err := u.jump(req.Host, req.ID)
			out := struct {
				Kind string `json:"kind,omitempty"`
				Err  string `json:"error,omitempty"`
			}{Kind: kind}
			if err != nil {
				out.Err = err.Error()
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(out)
		})
	}
	if u.note != nil {
		mux.HandleFunc("/ui/note", func(w http.ResponseWriter, r *http.Request) {
			var req struct{ Host, ID, Text string }
			if r.Method != http.MethodPost || json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<10)).Decode(&req) != nil {
				http.Error(w, "POST {host, id, text} only", http.StatusMethodNotAllowed)
				return
			}
			if !u.note(req.Host, req.ID, req.Text) {
				http.Error(w, "unknown session", http.StatusGone)
				return
			}
			w.WriteHeader(http.StatusNoContent)
		})
	}
	// POST /ui/update/check: the "check now" button. 200 with {update} (absent: up to date) or {error}.
	if u.version != nil && u.version.Check != nil {
		mux.HandleFunc("/ui/update/check", func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost {
				http.Error(w, "POST only", http.StatusMethodNotAllowed)
				return
			}
			var out struct {
				Update *Update `json:"update,omitempty"`
				Err    string  `json:"error,omitempty"`
			}
			up, err := u.version.Check(r.Context())
			if out.Update = up; err != nil {
				out.Err = err.Error()
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(out)
		})
	}
	if u.update != nil && u.openPage != nil {
		mux.HandleFunc("/ui/update/open", func(w http.ResponseWriter, r *http.Request) {
			up := u.update()
			if r.Method != http.MethodPost || up == nil {
				http.Error(w, "no update", http.StatusGone)
				return
			}
			if err := u.openPage(up.URL); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			w.WriteHeader(http.StatusNoContent)
		})
	}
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
