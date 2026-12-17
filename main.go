// Agentchi is a small always-on-top pet that shows the status of your
// AI coding agent sessions (Claude Code first).
package main

import (
	"embed"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"github.com/vienct/agentchi/internal/config"
	"github.com/vienct/agentchi/internal/notify"
	"github.com/vienct/agentchi/internal/server"
	"github.com/vienct/agentchi/internal/state"
)

//go:embed all:frontend
var frontend embed.FS

// defaultAddr is where hooks send events. Loopback only: remote machines
// reach it through an SSH reverse tunnel, never directly.
const defaultAddr = "127.0.0.1:47821"

// Window size when only the pet is shown. The frontend asks for bigger sizes
// when the session panel or a toast is visible.
const petW, petH = 128, 144

func main() {
	store := state.NewStore()
	if os.Getenv("AGENTCHI_NOTIFY") != "0" {
		store.OnChange(notify.Subscriber(notify.NotifySend, notify.Lang()))
	}

	var (
		mu     sync.Mutex
		resize func(w, h int)
	)
	api := server.Handler(store, notify.Lang(), func(w, h int) {
		mu.Lock()
		fn := resize
		mu.Unlock()
		if fn != nil {
			fn(w, h)
		}
	})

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

	sub, err := fs.Sub(frontend, "frontend")
	if err != nil {
		log.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.Handle("/api/", api)
	mux.Handle("/", http.FileServer(http.FS(sub)))

	app := application.New(application.Options{
		Name:        "Agentchi",
		Description: "A tiny pet that shows what your AI agents are doing",
		Assets:      application.AssetOptions{Handler: mux},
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
	var restoring sync.Mutex // held while we move the window ourselves

	// The window is anchored by its bottom-right corner so the pet stays put
	// while the panel grows up and to the left.
	mu.Lock()
	resize = func(w, h int) {
		restoring.Lock()
		defer restoring.Unlock()
		ow, oh := win.Size()
		if ow == w && oh == h {
			return
		}
		x, y := win.Position()
		win.SetSize(w, h)
		time.Sleep(60 * time.Millisecond) // let the window manager apply the size
		nw, nh := win.Size()
		nx, ny := x-(nw-ow), y-(nh-oh)
		if nx < 0 {
			nx = 0
		}
		if ny < 0 {
			ny = 0
		}
		win.SetPosition(nx, ny)
	}
	mu.Unlock()

	// Remember where the user dropped the pet.
	win.OnWindowEvent(events.Common.WindowDidMove, func(*application.WindowEvent) {
		if !restoring.TryLock() {
			return
		}
		defer restoring.Unlock()
		x, y := win.Position()
		w, h := win.Size()
		if err := config.Save(cfgPath, config.Anchor{Right: x + w, Bottom: y + h}); err != nil {
			log.Printf("agentchi: cannot save window position: %v", err)
		}
	})

	app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
		restoring.Lock()
		defer restoring.Unlock()
		// Some window managers ignore the initial size of a frameless window.
		win.SetSize(petW, petH)
		time.Sleep(60 * time.Millisecond)
		w, h := win.Size()
		if a, ok := config.Load(cfgPath); ok {
			win.SetPosition(a.Right-w, a.Bottom-h)
			return
		}
		if scr := app.Screen.GetPrimary(); scr != nil {
			wa := scr.WorkArea
			win.SetPosition(wa.X+wa.Width-w-24, wa.Y+wa.Height-h-24)
		}
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
