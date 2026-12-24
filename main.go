// Agentchi is a small always-on-top pet that shows the status of your
// AI coding agent sessions (Claude Code first).
package main

import (
	"context"
	"crypto/sha256"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"math"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"github.com/three-ball/agentchi/internal/autostart"
	"github.com/three-ball/agentchi/internal/config"
	"github.com/three-ball/agentchi/internal/diag"
	"github.com/three-ball/agentchi/internal/focus"
	"github.com/three-ball/agentchi/internal/install"
	"github.com/three-ball/agentchi/internal/mood"
	"github.com/three-ball/agentchi/internal/notify"
	"github.com/three-ball/agentchi/internal/perm"
	"github.com/three-ball/agentchi/internal/proc"
	"github.com/three-ball/agentchi/internal/server"
	"github.com/three-ball/agentchi/internal/session"
	"github.com/three-ball/agentchi/internal/state"
	"github.com/three-ball/agentchi/internal/sysload"
	"github.com/three-ball/agentchi/internal/tunnel"
	"github.com/three-ball/agentchi/internal/update"
	"github.com/three-ball/agentchi/internal/whip"
	"github.com/three-ball/agentchi/internal/wm"
)

//go:embed all:frontend
var frontend embed.FS

// scaled converts a size in CSS px to window units.
func scaled(v int, factor float64) int { return int(math.Ceil(float64(v)*factor - 0.001)) }

// defaultAddr is where hooks send events. Loopback only: remote machines
// reach it through an SSH reverse tunnel, never directly.
const defaultAddr = "127.0.0.1:47821"

// defaultPort is the port hooks use on a remote machine (its own loopback).
const defaultPort = 47821

// version is set at build time: -ldflags "-X main.version=1.2.3".
var version = "dev"

// petBox is the window size when only the pet is shown: the 32 px sprite at the chosen scale, plus 16 px each side
// and 40 px above / 8 px below (see frontend/style.css). The frontend asks for bigger sizes when the session panel or
// a toast is visible.
func petBox(scale int) (w, h int) { return 32*scale + 32, 32*scale + 48 }

func main() {
	if exe, err := os.Executable(); err == nil && runtime.GOOS == "windows" {
		install.HookExe = filepath.Join(shortPath(filepath.Dir(exe)), "agentchi-hook.exe")
	}
	if len(os.Args) > 1 && (os.Args[1] == "version" || os.Args[1] == "--version") {
		fmt.Println("agentchi", version)
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "hooks" {
		os.Exit(hooksCmd(os.Args[2:]))
	}
	if len(os.Args) > 1 && os.Args[1] == "diagnose" {
		os.Exit(diagnoseCmd())
	}
	if len(os.Args) > 1 && os.Args[1] == "hosts" {
		os.Exit(hostsCmd(os.Args[2:]))
	}
	if len(os.Args) > 1 {
		// The app takes no arguments. Never start it on a typo like `hools`.
		code := 2
		if a := os.Args[1]; a == "help" || a == "-h" || a == "--help" {
			code = 0
		} else {
			fmt.Fprintf(os.Stderr, "agentchi: unknown command %q\n", a)
		}
		fmt.Fprintln(os.Stderr, "usage: agentchi                 start the app\n       agentchi hooks ...       manage Claude Code hooks (see `agentchi hooks`)\n       agentchi hosts ...       manage SSH hosts (see `agentchi hosts`)\n       agentchi diagnose        print a report to attach to a bug (no messages or tokens in it)")
		os.Exit(code)
	}
	sess := chooseBackend()
	dlog := diag.Open(diag.DefaultPath())
	dlog.Logf("start agentchi %s, session %q, desktop %q", version, os.Getenv("XDG_SESSION_TYPE"), os.Getenv("XDG_CURRENT_DESKTOP"))
	store := state.NewStore()

	// Choices made in the menu: language (default: AGENTCHI_LANG / LANG) and pet size.
	var (
		setMu   sync.Mutex
		cfg     = config.LoadSettings(config.SettingsPath())
		menuSeq atomic.Int64 // bumped when the tray asks the pet to open its settings
	)
	getSettings := func() config.Settings {
		setMu.Lock()
		defer setMu.Unlock()
		return cfg
	}
	// Debug logging is off unless the Settings switch or AGENTCHI_DEBUG=1 turns it on. The log never holds messages,
	// prompts, project names or session ids: sessions appear as a short hash, window sizes and states as they are.
	dlog.SetDebug(cfg.Debug || os.Getenv("AGENTCHI_DEBUG") == "1")
	dlog.Debugf("env: session=%q desktop=%q backend=%q wayland=%v scale=%dx", os.Getenv("XDG_SESSION_TYPE"), os.Getenv("XDG_CURRENT_DESKTOP"), os.Getenv("GDK_BACKEND"), sess.Wayland, cfg.Scale)
	store.OnChange(func(prev state.Status, s state.Session) {
		sum := sha256.Sum256([]byte(s.ID))
		dlog.Debugf("session %x (%s): %s -> %s", sum[:3], s.Agent, prev, s.Status)
	})
	curLang := func() string {
		if l := getSettings().Lang; l != "" {
			return l
		}
		return notify.Lang()
	}
	petW, petH := petBox(getSettings().Scale)

	if os.Getenv("AGENTCHI_NOTIFY") != "0" {
		store.OnChange(func(prev state.Status, s state.Session) {
			notify.Subscriber(sendNotify, curLang())(prev, s)
		})
	}

	var (
		mu  sync.Mutex
		ops server.WindowOps // filled in once the window exists
	)
	tm := &tunnel.Manager{LocalAddr: envOr("AGENTCHI_ADDR", defaultAddr), Logf: log.Printf}
	if os.Getenv("AGENTCHI_NOTIFY") != "0" {
		tm.OnAlert = func(host string, up bool, lastErr string) {
			title, body := notify.TunnelMessage(curLang(), host, up, lastErr)
			_ = sendNotify(title, body)
		}
	}
	// Pending Allow/Deny requests from the PermissionRequest hook; answered from the dock (server.UIHandler).
	broker := perm.New()
	hw := &hookWatch{}
	stopHW := make(chan struct{})
	defer close(stopHW)
	go hw.run(stopHW)
	// Lunch and leave reminders (Monday to Friday): a goroutine checks the clock and the dock shows the latest as a toast.
	if dir, err := os.UserConfigDir(); err == nil {
		store.SetPrices(state.LoadPrices(filepath.Join(dir, "agentchi", "prices.json")))
	}
	// Notes the user wrote for sessions: kept in notes.json so they survive a restart, handed back when the session finishes.
	notesPath := ""
	if dir, err := os.UserConfigDir(); err == nil {
		notesPath = filepath.Join(dir, "agentchi", "notes.json")
	}
	store.LoadNotes(loadNotes(notesPath), func(m map[string]string) { saveNotes(notesPath, m) })
	// The machine's RAM and CPU, every 5 seconds: the dock sweats when either is nearly full.
	load := &sysload.Monitor{Root: os.Getenv("AGENTCHI_PROC_ROOT"), Threshold: func() int { return getSettings().OverloadPct() }}
	go func() {
		for ; ; time.Sleep(5 * time.Second) {
			prev := load.Status()
			load.Tick()
			if st := load.Status(); st.Seq != prev.Seq && st.Active && os.Getenv("AGENTCHI_NOTIFY") != "0" {
				title, body := notify.LoadMessage(curLang(), st)
				_ = notify.NotifySend(title, body)
			}
		}
	}()
	var remind atomic.Pointer[server.Reminder]
	remind.Store(&server.Reminder{})
	go func() {
		rm := mood.NewReminder(mood.DefaultPath())
		for ; ; time.Sleep(20 * time.Second) {
			st := getSettings()
			slots := []mood.Slot{{Kind: "lunch", At: st.LunchAt(), Lines: mood.Lunch}, {Kind: "leave", At: st.LeaveAt(), Lines: mood.Leave}}
			f, ok := rm.Due(time.Now(), slots, curLang(), store.Active())
			if !ok {
				continue
			}
			remind.Store(&server.Reminder{Seq: remind.Load().Seq + 1, Kind: f.Kind, Title: f.Title, Sub: f.Sub})
			if os.Getenv("AGENTCHI_NOTIFY") != "0" {
				_ = sendNotify(f.Title, f.Sub)
			}
		}
	}()
	// The window does not exist yet; the API calls the real window operations once they are set.
	var diagInfo func() diag.Live // set once the window exists
	api := server.Handler(store, curLang(), &server.WindowOps{
		Remind:   func() server.Reminder { return *remind.Load() },
		Load:     load.Status,
		Settings: func() (string, config.Settings) { return curLang(), getSettings() },
		SetSettings: func(ns config.Settings) {
			mu.Lock()
			fn := ops.SetSettings
			mu.Unlock()
			if fn != nil {
				fn(ns)
			}
		},
		MenuSeq: func() int { return int(menuSeq.Load()) },
		Resize: func(w, h int) server.Flips {
			mu.Lock()
			fn := ops.Resize
			mu.Unlock()
			if fn == nil {
				return server.Flips{}
			}
			return fn(w, h)
		},
		Flips: func() server.Flips {
			mu.Lock()
			fn := ops.Flips
			mu.Unlock()
			if fn == nil {
				return server.Flips{}
			}
			return fn()
		},
		PageScale: func(dpr float64, vw, vh int) {
			mu.Lock()
			fn := ops.PageScale
			mu.Unlock()
			if fn != nil {
				fn(dpr, vw, vh)
			}
		},
		Shape: func(r []server.Rect) error {
			mu.Lock()
			fn := ops.Shape
			mu.Unlock()
			if fn == nil {
				return errors.New("window not ready")
			}
			return fn(r)
		},
	}, tm.Statuses, server.WithPermissions(broker, 0), server.WithHooks(hw.gaps), server.WithWhip(whip.New()), server.WithTitles(sessionTitles()),
		server.WithDiag(func() diag.Live {
			mu.Lock()
			fn := diagInfo
			mu.Unlock()
			if fn == nil {
				return diag.Live{Version: version, Lines: dlog.Lines()}
			}
			return fn()
		}))

	addr := os.Getenv("AGENTCHI_ADDR")
	if addr == "" {
		addr = defaultAddr
	}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("agentchi: cannot listen on %s (already running?): %v", addr, err)
	}
	go func() { log.Fatal(http.Serve(ln, api)) }()
	log.Printf("agentchi: listening for hook events on http://%s/event", addr)

	// One supervised SSH reverse tunnel per remote machine in hosts.json.
	tctx, stopTunnels := context.WithCancel(context.Background())
	// Stop every ssh before exiting so none is left holding the remote port.
	shutdown := func() {
		stopTunnels()
		tm.Wait()
	}
	defer shutdown()
	if hosts, err := config.LoadHosts(config.HostsPath()); err != nil {
		log.Printf("agentchi: ignoring hosts.json: %v", err)
	} else {
		seen := map[string]string{}
		for _, h := range hosts {
			port := h.Port(defaultPort)
			if id, err := tunnel.Identity("", h.SSH); err == nil {
				key := fmt.Sprintf("%s/%d", id, port)
				if first, dup := seen[key]; dup {
					log.Printf("agentchi: %q is the same server as %q (%s); skipping it. Remove one with `agentchi hosts remove`", h.SSH, first, id)
					continue
				}
				seen[key] = h.SSH
			}
			log.Printf("agentchi: opening tunnel to %s (remote port %d)", h.SSH, port)
			tm.Start(tctx, h.SSH, port)
		}
	}

	sub, err := fs.Sub(frontend, "frontend")
	if err != nil {
		log.Fatal(err)
	}
	var quitApp func() // set once the app exists
	mux := http.NewServeMux()
	mux.Handle("/api/", api)
	var latest atomic.Pointer[server.Update] // a newer release than this one, once GitHub said so
	go checkUpdates(getSettings, &latest)
	ver := server.Version{Current: version, Apt: aptRepo()}
	if canCheck() {
		ver.Check = func(ctx context.Context) (*server.Update, error) { return checkNow(ctx, &latest) }
	}
	// The tray's "Check for updates": the answer comes as a desktop notification, and the release page opens.
	var trayCheck func()
	if canCheck() {
		trayCheck = func() {
			up, err := checkNow(context.Background(), &latest)
			title, body := notify.UpdateMessage(curLang(), version, up != nil, err != nil)
			if up != nil {
				body = up.Version
				if err := openPage(up.URL); err != nil {
					log.Printf("agentchi: cannot open the release page: %v", err)
				}
			}
			_ = notify.NotifySend(title, body)
		}
	}
	mux.Handle("/ui/", server.UIHandler(broker, server.WithQuit(func() { quitApp() }), server.WithNotes(store.SetNote),
		server.WithAutostart(server.Autostart{
			Get: func() bool { return autostart.Enabled(autostart.Path()) },
			Set: func(on bool) error { return autostart.Set(autostart.Path(), autostart.Exe(), on) },
		}),
		server.WithJump(func(host, id string) (string, error) {
			for _, s := range store.Snapshot().Sessions {
				if s.Host == host && s.ID == id {
					kind, err := focus.Jump(focus.Target{ID: s.ID, Agent: s.Agent, Name: s.Name, CWD: s.CWD})
					return map[focus.Kind]string{focus.Desktop: "desktop", focus.Terminal: "terminal"}[kind], err
				}
			}
			return "", errors.New("unknown session")
		}),
		server.WithUpdate(latest.Load, openPage), server.WithVersion(ver))) // not on the hook port: remote machines reach that one through the tunnels
	mux.Handle("/", http.FileServer(http.FS(sub)))

	app := application.New(application.Options{
		Name:        "Agentchi",
		Description: "A tiny pet that shows what your AI agents are doing",
		Assets:      application.AssetOptions{Handler: mux},
		Services:    platformServices(),
	})

	win := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:             "pet",
		Title:            "Agentchi",
		URL:              "/",
		Width:            petW,
		Height:           petH,
		Frameless:        true,
		AlwaysOnTop:      true,
		MinWidth:         petW,
		MinHeight:        petH,
		DisableResize:    true,
		BackgroundType:   application.BackgroundTypeTransparent,
		BackgroundColour: application.NewRGBA(0, 0, 0, 0),
		Linux: application.LinuxWindow{
			WindowIsTranslucent:     true,
			WebviewGpuPolicy:        application.WebviewGpuPolicyNever,
			WindowDidMoveDebounceMS: 300,
		},
	})

	cfgPath := config.DefaultPath()
	wmKind := wm.Detect(os.Getenv("SWAYSOCK"))
	var restoring sync.Mutex // held while we move the window ourselves

	// The pet keeps its screen position (home is the window rectangle when only the pet is shown). The window grows
	// from it up and to the left, or down and/or to the right when the pet is near a screen edge (config.Place).
	var (
		layoutMu   sync.Mutex // guards the fields below
		home       = config.Rect{W: petW, H: petH}
		flips      server.Flips
		reqW, reqH = petW, petH // size the frontend asked for last
		factor     = 1.0        // window units per CSS px (Windows: see server.WindowOps.PageScale)
		pageInfo   string       // what the page last reported, for diagnose
	)
	// layout resizes and moves the window to size w×h around home. The caller holds restoring.
	layout := func(w, h int) server.Flips {
		layoutMu.Lock()
		defer layoutMu.Unlock()
		reqW, reqH = w, h
		w, h = scaled(w, factor), scaled(h, factor)
		ow, oh := win.Size()
		ox, oy := win.Position()
		resized := ow != w || oh != h
		if resized {
			win.SetSize(w, h)
			time.Sleep(60 * time.Millisecond) // let the window manager apply the size
		}
		nw, nh := win.Size()
		l := config.Place(home, nw, nh, workAreas(app))
		moved := false
		if x, y := win.Position(); x != l.X || y != l.Y {
			moved = true
			win.SetPosition(l.X, l.Y)
			if wmKind != wm.None { // Sway ignores the window's own move request: ask it directly
				if err := wm.Move(wmKind, l.X, l.Y); err != nil {
					log.Printf("agentchi: cannot move the window: %v", err)
				}
			}
		}
		flips = server.Flips{X: l.FlipX, Y: l.FlipY}
		fx, fy := win.Position()
		fw, fh := win.Size()
		dlog.Logf("layout: asked %dx%d, was %dx%d at %d,%d, now %dx%d at %d,%d (wanted %d,%d) flip x=%v y=%v", w, h, ow, oh, ox, oy, fw, fh, fx, fy, l.X, l.Y, flips.X, flips.Y)
		if (resized || moved) && os.Getenv("AGENTCHI_REPAINT") != "0" {
			// A transparent window that just shrank or moved can keep a stale piece of its old content on screen.
			// Repaint it now, and again once the window manager and compositor have settled.
			repaint := func() { application.InvokeAsync(func() { redrawWindow(win.NativeWindow()) }) }
			repaint()
			time.AfterFunc(150*time.Millisecond, repaint)
			time.AfterFunc(600*time.Millisecond, repaint)
		}
		return flips
	}
	// setHome moves the pet to the window rectangle given by its current position and size,
	// pulled back inside the nearest monitor.
	setHome := func(a config.Anchor) {
		layoutMu.Lock()
		defer layoutMu.Unlock()
		pw, ph := petBox(getSettings().Scale)
		pw, ph = scaled(pw, factor), scaled(ph, factor)
		a = config.Clamp(a, pw, ph, workAreas(app))
		home = config.Rect{X: a.Right - pw, Y: a.Bottom - ph, W: pw, H: ph}
	}
	saveHome := func() {
		layoutMu.Lock()
		a := config.Anchor{Right: home.X + home.W, Bottom: home.Y + home.H}
		layoutMu.Unlock()
		if err := config.Save(cfgPath, a); err != nil {
			log.Printf("agentchi: cannot save window position: %v", err)
		}
	}

	mu.Lock()
	ops.Resize = func(w, h int) server.Flips {
		restoring.Lock()
		defer restoring.Unlock()
		return layout(w, h)
	}
	ops.Flips = func() server.Flips {
		layoutMu.Lock()
		defer layoutMu.Unlock()
		return flips
	}
	ops.SetSettings = func(ns config.Settings) {
		ns = ns.Normalize()
		setMu.Lock()
		old := cfg
		cfg = ns
		setMu.Unlock()
		if ns != old {
			dlog.Debugf("settings changed: %s", settingsDiff(old, ns))
		}
		dlog.SetDebug(ns.Debug || os.Getenv("AGENTCHI_DEBUG") == "1")
		if err := config.SaveSettings(config.SettingsPath(), ns); err != nil {
			log.Printf("agentchi: cannot save settings: %v", err)
		}
		if ns.Scale == old.Scale {
			return
		}
		// A bigger or smaller Mochi grows or shrinks around its bottom-right corner, which stays where it was.
		restoring.Lock()
		defer restoring.Unlock()
		layoutMu.Lock()
		a := config.Anchor{Right: home.X + home.W, Bottom: home.Y + home.H}
		rw, rh := reqW, reqH
		layoutMu.Unlock()
		setHome(a)
		layout(rw, rh)
		saveHome()
	}
	ops.PageScale = func(dpr float64, vw, vh int) {
		var dpi int
		application.InvokeSync(func() { dpi = windowDPI(win.NativeWindow()) })
		if dpi <= 0 {
			return // only Windows converts
		}
		f := dpr * 96 / float64(dpi)
		info := fmt.Sprintf("dpr %.2f, window dpi %d, viewport %dx%d, factor %.2f", dpr, dpi, vw, vh, f)
		layoutMu.Lock()
		changed := math.Abs(f-factor) > 0.01
		if info != pageInfo {
			dlog.Logf("page scale: %s", info)
		}
		factor, pageInfo = f, info
		a := config.Anchor{Right: home.X + home.W, Bottom: home.Y + home.H}
		rw, rh := reqW, reqH
		layoutMu.Unlock()
		if !changed {
			return
		}
		restoring.Lock()
		defer restoring.Unlock()
		setHome(a)
		layout(rw, rh)
	}
	ops.Shape = func(rects []server.Rect) error {
		layoutMu.Lock()
		fac := factor
		layoutMu.Unlock()
		flat := make([][4]int, 0, len(rects))
		for _, r := range rects {
			if r.W > 0 && r.H > 0 {
				x, y := int(math.Floor(float64(r.X)*fac)), int(math.Floor(float64(r.Y)*fac))
				flat = append(flat, [4]int{x, y, int(math.Ceil(float64(r.X+r.W)*fac)) - x, int(math.Ceil(float64(r.Y+r.H)*fac)) - y})
			}
		}
		var err error
		application.InvokeSync(func() { err = setInputShape(win.NativeWindow(), flat) })
		dlog.Logf("input shape: %d rects, error %v", len(flat), err)
		if os.Getenv("AGENTCHI_DEBUG") == "1" {
			log.Printf("agentchi: input shape %v: %v", flat, err)
		}
		return err
	}
	diagInfo = func() diag.Live {
		layoutMu.Lock()
		defer layoutMu.Unlock()
		x, y := win.Position()
		w, h := win.Size()
		d := diag.Live{
			Version: version,
			Window:  fmt.Sprintf("%dx%d at %d,%d", w, h, x, y),
			Home:    fmt.Sprintf("%dx%d at %d,%d", home.W, home.H, home.X, home.Y),
			Asked:   fmt.Sprintf("%dx%d", reqW, reqH),
			Flip:    fmt.Sprintf("x=%v y=%v", flips.X, flips.Y),
			Scale:   getSettings().Scale,
			Page:    pageInfo,
			Debug:   dlog.Debug(),
			LogPath: dlog.Path(),
			Lines:   dlog.Lines(),
		}
		for _, a := range workAreas(app) {
			d.Screens = append(d.Screens, fmt.Sprintf("%+v", a))
		}
		return d
	}
	mu.Unlock()
	go func() { // while debug logging is on, note the window once a minute, so a glitch has its surroundings
		for range time.Tick(time.Minute) {
			if dlog.Debug() {
				d := diagInfo()
				dlog.Debugf("window: %s, pet only %s, asked %s, flip %s", d.Window, d.Home, d.Asked, d.Flip)
			}
		}
	}()

	// Remember where the user dropped the pet.
	win.OnWindowEvent(events.Common.WindowDidMove, func(*application.WindowEvent) {
		if !restoring.TryLock() {
			return
		}
		defer restoring.Unlock()
		x, y := win.Position()
		w, h := win.Size()
		layoutMu.Lock()
		a := config.Anchor{Right: x + w, Bottom: y + h}
		if flips.X { // the window grows to the right: its left edge is the pet's
			a.Right = x + home.W
		}
		if flips.Y {
			a.Bottom = y + home.H
		}
		rw, rh := reqW, reqH
		layoutMu.Unlock()
		setHome(a)
		// Dropped near an edge or off screen: re-place the window (and flip an open panel) around the pet.
		layout(rw, rh)
		saveHome()
	})

	app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
		if sess.Wayland {
			// GNOME: show on every workspace, stay above, stay out of Alt+Tab.
			application.InvokeSync(func() { setDockHints(win.NativeWindow()) })
		}
		restoring.Lock()
		// Some window managers ignore the initial size of a frameless window.
		win.SetSize(petW, petH)
		time.Sleep(60 * time.Millisecond)
		if a, ok := config.Load(cfgPath); ok {
			setHome(a) // monitors may have changed since last run
		} else if scr := app.Screen.GetPrimary(); scr != nil {
			wa := scr.WorkArea
			setHome(config.Anchor{Right: wa.X + wa.Width - 24, Bottom: wa.Y + wa.Height - 24})
		}
		layout(petW, petH)
		restoring.Unlock()
		if os.Getenv("AGENTCHI_DEBUG") == "1" {
			log.Printf("agentchi: work areas %+v, home %+v", workAreas(app), home)
		}
		if os.Getenv("AGENTCHI_TRAY") != "0" {
			startTray(app, store, tm, trayOps{
				lang:     curLang,
				settings: getSettings,
				set: func(ns config.Settings) {
					mu.Lock()
					fn := ops.SetSettings
					mu.Unlock()
					fn(ns)
				},
				openSettings: func() { menuSeq.Add(1) },
				version:      version,
				checkUpdate:  trayCheck,
			}, func(show bool) {
				restoring.Lock()
				defer restoring.Unlock()
				if !show {
					win.Hide()
					return
				}
				win.Show()
				layoutMu.Lock()
				w, h := reqW, reqH
				layoutMu.Unlock()
				layout(w, h) // some window managers forget the position of a hidden window
			})
		}
	})

	quitApp = app.Quit

	// Ctrl+C, `kill` and a closed terminal quit the app cleanly, so shutdown runs.
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	go func() {
		<-sigs
		app.Quit()
	}()
	err = app.Run()
	shutdown()
	if err != nil {
		log.Fatal(err)
	}
}

// chooseBackend picks the GDK backend before GTK starts. On a Wayland session it asks for XWayland, where the dock can
// stay on top and remember its position (see internal/session). AGENTCHI_BACKEND=x11|wayland|auto overrides.
func chooseBackend() session.Info {
	info := session.Detect(session.Env{
		SessionType:    os.Getenv("XDG_SESSION_TYPE"),
		WaylandDisplay: os.Getenv("WAYLAND_DISPLAY"),
		Display:        os.Getenv("DISPLAY"),
		GdkBackend:     os.Getenv("GDK_BACKEND"),
		Override:       os.Getenv("AGENTCHI_BACKEND"),
		Desktop:        os.Getenv("XDG_CURRENT_DESKTOP"),
	})
	if info.Backend != "" {
		os.Setenv("GDK_BACKEND", info.Backend)
	}
	if info.Note != "" {
		log.Printf("agentchi: %s", info.Note)
	}
	return info
}

func workAreas(app *application.App) []config.Area {
	var out []config.Area
	for _, s := range app.Screen.GetAll() {
		out = append(out, config.Area{X: s.WorkArea.X, Y: s.WorkArea.Y, W: s.WorkArea.Width, H: s.WorkArea.Height})
	}
	return out
}

// hooksCmd implements
//
//	agentchi hooks install|uninstall|status [--agent claude|codex] [--ssh HOST] [settings.json]
//
// With --ssh the hooks are changed on that machine instead (it needs python3
// and curl there). The remote hooks post to 127.0.0.1:<remote port>, which the
// tunnel started by the app forwards back to this machine.
func hooksCmd(args []string) int {
	usage := func() int {
		fmt.Fprintln(os.Stderr, "usage: agentchi hooks install|uninstall|status [--agent claude|codex] [--ssh HOST] [--statusline] [path/to/settings.json]")
		return 2
	}
	if len(args) == 0 {
		return usage()
	}
	action := args[0]
	var sshHost, path string
	statusline := false
	agent := "claude"
	rest := args[1:]
	for i := 0; i < len(rest); i++ {
		switch {
		case rest[i] == "--ssh" && i+1 < len(rest):
			sshHost = rest[i+1]
			i++
		case rest[i] == "--agent" && i+1 < len(rest) && (rest[i+1] == "claude" || rest[i+1] == "codex"):
			agent = rest[i+1]
			i++
		case rest[i] == "--statusline" && agent == "claude":
			statusline = true
		case strings.HasPrefix(rest[i], "-"):
			return usage()
		default:
			path = rest[i]
		}
	}
	if action != "install" && action != "uninstall" && action != "status" {
		return usage()
	}
	addr := os.Getenv("AGENTCHI_ADDR")
	if addr == "" {
		addr = defaultAddr
	}

	if sshHost != "" {
		port := defaultPort
		hosts, _ := config.LoadHosts(config.HostsPath())
		for _, h := range hosts {
			if h.SSH == sshHost {
				port = h.Port(defaultPort)
			}
		}
		r, err := install.Remote("", sshHost, action, fmt.Sprintf("127.0.0.1:%d", port), path, agent, statusline)
		if err != nil {
			fmt.Fprintln(os.Stderr, "agentchi:", err)
			return 1
		}
		fmt.Printf("%s:%s %s: hooks on %v\n", sshHost, r.Path, action, r.Events)
		statuslineNote(action, r.Statusline)
		if action == "install" {
			codexNote(agent)
		}
		if action == "install" {
			// Remember the machine so the app opens its tunnel.
			if other := sameServer(hosts, sshHost); other != "" {
				fmt.Fprintf(os.Stderr, "agentchi: %q is the same server as %q; not adding it again\n", sshHost, other)
			} else if hosts, added := config.AddHost(hosts, sshHost); added {
				if err := config.SaveHosts(config.HostsPath(), hosts); err != nil {
					fmt.Fprintln(os.Stderr, "agentchi: cannot save host list:", err)
					return 1
				}
				fmt.Printf("added %s to %s (the tunnel opens next time Agentchi starts)\n", sshHost, config.HostsPath())
			}
		}
		return 0
	}

	if path == "" {
		p, err := install.DefaultSettingsPath(agent)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		path = p
	}
	var (
		list []string
		err  error
	)
	switch action {
	case "install":
		list, err = install.Install(agent, path, addr)
		if err == nil && statusline {
			var on bool
			if on, err = install.InstallStatusline(path, addr); err == nil {
				statuslineNote(action, on)
			}
		}
		if err == nil {
			if len(list) == 0 {
				fmt.Printf("already installed in %s\n", path)
			} else {
				fmt.Printf("added hooks %v to %s (original saved as %s.agentchi.bak)\n", list, path, path)
			}
			codexNote(agent)
		}
	case "uninstall":
		list, err = install.Uninstall(path)
		if err == nil {
			fmt.Printf("removed hooks %v from %s\n", list, path)
			if agent == "claude" {
				var off bool
				if off, err = install.UninstallStatusline(path); err == nil {
					statuslineNote(action, off)
				}
			}
		}
	case "status":
		list, err = install.Status(agent, path)
		if err == nil {
			fmt.Printf("%s: agentchi hooks on %v\n", path, list)
			if agent == "claude" {
				var on bool
				if on, err = install.StatuslineStatus(path); err == nil {
					statuslineNote(action, on)
				}
			}
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "agentchi:", err)
		return 1
	}
	return 0
}

// statuslineNote says what happened to the status line (the source of the quota numbers).
func statuslineNote(action string, on bool) {
	switch {
	case action == "status":
		fmt.Printf("status line reports the quota to Agentchi: %v\n", on)
	case action == "uninstall" && on:
		fmt.Println("status line: your own is back")
	case action == "install" && on:
		fmt.Println("status line now also reports your Claude quota to Agentchi (yours keeps working); `hooks uninstall` puts it back")
	case action == "install":
		fmt.Println("status line already reports the quota")
	}
}

// codexNote reminds that Codex runs a hook only after the user has trusted it once.
func codexNote(agent string) {
	if agent == "codex" {
		fmt.Println("note: Codex asks you to review new hooks once. Open Codex and run /hooks to trust the Agentchi hooks, or they will not run.")
	}
}

// hostsCmd implements `agentchi hosts add|remove|list`: the machines whose
// hooks reach Agentchi through an SSH reverse tunnel.
func hostsCmd(args []string) int {
	usage := func() int {
		fmt.Fprintln(os.Stderr, "usage: agentchi hosts list | add HOST | remove HOST   (HOST is anything `ssh` accepts)")
		return 2
	}
	if len(args) == 0 {
		return usage()
	}
	path := config.HostsPath()
	hosts, err := config.LoadHosts(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "agentchi:", err)
		return 1
	}
	switch {
	case args[0] == "list":
		for _, h := range hosts {
			fmt.Printf("%s (remote port %d)\n", h.SSH, h.Port(defaultPort))
		}
		return 0
	case (args[0] == "add" || args[0] == "remove") && len(args) == 2:
		var changed bool
		if args[0] == "add" {
			if other := sameServer(hosts, args[1]); other != "" {
				fmt.Fprintf(os.Stderr, "agentchi: %q is the same server as %q; both would fight over one port. Not adding.\n", args[1], other)
				return 1
			}
			hosts, changed = config.AddHost(hosts, args[1])
		} else {
			hosts, changed = config.RemoveHost(hosts, args[1])
		}
		if changed {
			if err := config.SaveHosts(path, hosts); err != nil {
				fmt.Fprintln(os.Stderr, "agentchi:", err)
				return 1
			}
		}
		fmt.Printf("%s: %s %s\n", args[0], args[1], map[bool]string{true: "done", false: "nothing to change"}[changed])
		return 0
	}
	return usage()
}

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

// sameServer returns an existing host that resolves to the same server as
// host under a different name, or "".
func sameServer(hosts []config.Host, host string) string {
	id, err := tunnel.Identity("", host)
	if err != nil {
		return ""
	}
	for _, h := range hosts {
		if hid, err := tunnel.Identity("", h.SSH); err == nil && hid == id && h.SSH != host {
			return h.SSH
		}
	}
	return ""
}

// canCheck reports whether this build may ask GitHub for releases at all.
func canCheck() bool { return version != "dev" && os.Getenv("AGENTCHI_UPDATE_CHECK") != "0" }

// checkNow asks GitHub for the latest release, remembers it in latest, and returns it (nil when up to date).
func checkNow(ctx context.Context, latest *atomic.Pointer[server.Update]) (*server.Update, error) {
	rel, newer, err := update.Check(ctx, http.DefaultClient, envOr("AGENTCHI_UPDATE_URL", update.LatestURL), version)
	if err != nil {
		return nil, err // what an earlier check found still stands
	}
	var up *server.Update
	if newer {
		up = &server.Update{Version: rel.Version, URL: rel.URL, Deb: rel.Deb}
	}
	latest.Store(up)
	return up, nil
}

// checkUpdates checks shortly after start and then twice a day, unless the user turned it off in Settings (read
// each time; the button and the tray item still work then, since the user asks).
func checkUpdates(settings func() config.Settings, latest *atomic.Pointer[server.Update]) {
	if !canCheck() {
		return
	}
	for wait := 20 * time.Second; ; wait = 12 * time.Hour {
		time.Sleep(wait)
		if settings().NoUpdateCheck {
			latest.Store(nil)
			continue
		}
		if _, err := checkNow(context.Background(), latest); err != nil {
			log.Printf("agentchi: update check: %v", err)
		}
	}
}

// aptRepo reports whether the project's apt repository is set up on this machine.
func aptRepo() bool {
	for _, p := range []string{"/etc/apt/sources.list.d/agentchi.list", "/etc/apt/sources.list.d/agentchi.sources"} {
		if _, err := os.Stat(p); err == nil {
			return true
		}
	}
	return false
}

// openPage opens a release page in the user's browser. Only pages of this project's releases are opened.
func openPage(url string) error {
	if !strings.HasPrefix(url, update.PagePrefix) {
		return fmt.Errorf("not a release page: %s", url)
	}
	cmd := proc.OpenURL(url)
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait()
	return nil
}

// loadNotes reads the saved session notes (host/id -> text); a missing or broken file gives none.
func loadNotes(path string) map[string]string {
	var m map[string]string
	if path != "" {
		if b, err := os.ReadFile(path); err == nil {
			_ = json.Unmarshal(b, &m)
		}
	}
	return m
}

func saveNotes(path string, m map[string]string) {
	if path == "" {
		return
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return
	}
	b, _ := json.MarshalIndent(m, "", "  ")
	if err := os.WriteFile(path, append(b, '\n'), 0o600); err != nil {
		log.Printf("agentchi: cannot save notes: %v", err)
	}
}

// diagnoseCmd implements `agentchi diagnose`: a report of the desktop setup and of what the running app did to its
// window, to attach to a bug report. It holds no messages, prompts, project names or tokens.
func diagnoseCmd() int {
	addr := envOr("AGENTCHI_ADDR", defaultAddr)
	var live *diag.Live
	var lerr error
	c := &http.Client{Timeout: 3 * time.Second}
	if resp, err := c.Get("http://" + addr + "/api/diag"); err != nil {
		lerr = err
	} else {
		var d diag.Live
		if err := json.NewDecoder(resp.Body).Decode(&d); err != nil {
			lerr = err
		} else {
			live = &d
		}
		resp.Body.Close()
	}
	diag.Write(os.Stdout, version, live, lerr)
	return 0
}

// settingsDiff names the settings that differ, with their new values (none of them is private), for the debug log.
func settingsDiff(a, b config.Settings) string {
	ja, _ := json.Marshal(a)
	jb, _ := json.Marshal(b)
	var ma, mb map[string]any
	_ = json.Unmarshal(ja, &ma)
	_ = json.Unmarshal(jb, &mb)
	var out []string
	for k, v := range mb {
		if fmt.Sprint(v) != fmt.Sprint(ma[k]) {
			out = append(out, fmt.Sprintf("%s=%v", k, v))
		}
	}
	for k := range ma {
		if _, ok := mb[k]; !ok {
			out = append(out, k+" cleared")
		}
	}
	sort.Strings(out)
	return strings.Join(out, ", ")
}
