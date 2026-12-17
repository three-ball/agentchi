// Agentchi is a small always-on-top pet that shows the status of your
// AI coding agent sessions (Claude Code first).
package main

import (
	"embed"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"github.com/three-ball/agentchi/internal/config"
	"github.com/three-ball/agentchi/internal/install"
	"github.com/three-ball/agentchi/internal/notify"
	"github.com/three-ball/agentchi/internal/server"
	"github.com/three-ball/agentchi/internal/state"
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
	if len(os.Args) > 1 && os.Args[1] == "hooks" {
		os.Exit(hooksCmd(os.Args[2:]))
	}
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

// hooksCmd implements `agentchi hooks install|uninstall|status [settings.json]`.
func hooksCmd(args []string) int {
	usage := func() int {
		fmt.Fprintln(os.Stderr, "usage: agentchi hooks install|uninstall|status [path/to/settings.json]")
		return 2
	}
	if len(args) == 0 {
		return usage()
	}
	path := ""
	if len(args) > 1 {
		path = args[1]
	} else {
		p, err := install.DefaultSettingsPath()
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		path = p
	}
	addr := os.Getenv("AGENTCHI_ADDR")
	if addr == "" {
		addr = defaultAddr
	}
	var (
		list []string
		err  error
	)
	switch args[0] {
	case "install":
		list, err = install.Install(path, addr)
		if err == nil {
			if len(list) == 0 {
				fmt.Printf("already installed in %s\n", path)
			} else {
				fmt.Printf("added hooks %v to %s (original saved as %s.agentchi.bak)\n", list, path, path)
			}
		}
	case "uninstall":
		list, err = install.Uninstall(path)
		if err == nil {
			fmt.Printf("removed hooks %v from %s\n", list, path)
		}
	case "status":
		list, err = install.Status(path)
		if err == nil {
			fmt.Printf("%s: agentchi hooks on %v\n", path, list)
		}
	default:
		return usage()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "agentchi:", err)
		return 1
	}
	return 0
}
