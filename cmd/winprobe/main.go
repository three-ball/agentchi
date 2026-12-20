//go:build windows

// winprobe is the phase 0 test exe for the Windows port. It answers four questions:
//  1. can the transparent area of the pet window be click-through (region vs poll)?
//  2. do Windows toasts show (Wails notifications service, PowerShell fallback)?
//  3. do Claude `type:"http"` hooks and exec-form command hooks reach us?
//  4. does the window stay on top, draggable and transparent?
package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"
	"golang.org/x/sys/windows"
)

//go:embed all:web
var web embed.FS

const addr = "127.0.0.1:47821"

var (
	user32           = windows.NewLazySystemDLL("user32.dll")
	gdi32            = windows.NewLazySystemDLL("gdi32.dll")
	pSetWindowRgn    = user32.NewProc("SetWindowRgn")
	pGetCursorPos    = user32.NewProc("GetCursorPos")
	pGetWindowRect   = user32.NewProc("GetWindowRect")
	pGetDpiForWindow = user32.NewProc("GetDpiForWindow")
	pCreateRectRgn   = gdi32.NewProc("CreateRectRgn")
)

type point struct{ X, Y int32 }
type rect struct{ L, T, R, B int32 }

var (
	mu          sync.Mutex
	mode        = "none"
	interactive = true
	clicks      int
	evCount     int
	last        string
)

func logf(format string, a ...any) {
	line := time.Now().Format("15:04:05.000 ") + fmt.Sprintf(format, a...)
	fmt.Println(line)
	if f, err := os.OpenFile("winprobe.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644); err == nil {
		fmt.Fprintln(f, line)
		f.Close()
	}
}

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "hook": // exec-form hook test: forward stdin to the running probe
			body, _ := io.ReadAll(os.Stdin)
			resp, err := http.Post("http://"+addr+"/event?src=exec&args="+strings.Join(os.Args[2:], ","), "application/json", strings.NewReader(string(body)))
			if err != nil {
				fmt.Fprintln(os.Stderr, "winprobe hook:", err)
				os.Exit(0) // never break the agent
			}
			resp.Body.Close()
			return
		case "toast": // winprobe toast [wails|ps]
			via := "wails"
			if len(os.Args) > 2 {
				via = os.Args[2]
			}
			resp, err := http.Get("http://" + addr + "/api/toast?via=" + via)
			if err != nil {
				fmt.Println("probe is not running:", err)
				os.Exit(1)
			}
			b, _ := io.ReadAll(resp.Body)
			fmt.Println(string(b))
			return
		}
		fmt.Println("usage: winprobe [region|poll|none]   (default none)\n       winprobe toast [wails|ps]\n       winprobe hook   (reads a hook payload on stdin)")
		if os.Args[1] != "region" && os.Args[1] != "poll" && os.Args[1] != "none" {
			return
		}
		mode = os.Args[1]
	}
	if m := os.Getenv("AGENTCHI_CLICKTHRU"); m != "" && len(os.Args) == 1 {
		mode = m
	}
	logf("winprobe starting, click-through mode = %s", mode)

	notif := notifications.New()
	sub, _ := fs.Sub(web, "web")
	mux := http.NewServeMux()
	mux.HandleFunc("/api/state", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		json.NewEncoder(w).Encode(map[string]any{"mode": mode, "interactive": interactive, "clicks": clicks, "events": evCount, "last": last})
	})
	mux.HandleFunc("/api/click", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		clicks++
		n := clicks
		mu.Unlock()
		logf("CLICK on the button (#%d): the interactive area receives clicks", n)
	})
	mux.HandleFunc("/api/toast", func(w http.ResponseWriter, r *http.Request) {
		via := r.URL.Query().Get("via")
		var err error
		switch via {
		case "ps":
			err = psToast("Agentchi probe (PowerShell)", "If you can read this, PowerShell toasts work.")
		default:
			err = notif.SendNotification(notifications.NotificationOptions{ID: fmt.Sprint(time.Now().UnixNano()), Title: "Agentchi probe (Wails)", Body: "If you can read this, Wails toasts work."})
		}
		logf("TOAST via %s: err=%v", via, err)
		fmt.Fprintf(w, "toast via %s: err=%v\n", via, err)
	})
	hookHandler := func(kind string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			b, _ := io.ReadAll(r.Body)
			var p struct {
				Event string `json:"hook_event_name"`
			}
			json.Unmarshal(b, &p)
			s := string(b)
			if len(s) > 160 {
				s = s[:160] + "..."
			}
			mu.Lock()
			evCount++
			last = p.Event
			mu.Unlock()
			logf("HOOK %s src=%q event=%q content-type=%q body=%s", kind, r.URL.Query().Get("src"), p.Event, r.Header.Get("Content-Type"), s)
			w.WriteHeader(http.StatusNoContent)
		}
	}
	mux.HandleFunc("/event", hookHandler("event"))
	mux.HandleFunc("/permission", hookHandler("permission (answered 204, nothing decided)"))
	mux.Handle("/", http.FileServer(http.FS(sub)))

	ln, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("cannot listen on %s (is another Agentchi running? quit it first): %v", addr, err)
	}
	go http.Serve(ln, mux)
	logf("listening on http://%s/event", addr)

	app := application.New(application.Options{
		Name:     "Agentchi",
		Assets:   application.AssetOptions{Handler: mux},
		Services: []application.Service{application.NewService(notif)},
	})
	win := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name: "pet", Title: "Agentchi probe", URL: "/",
		Width: 200, Height: 200, Frameless: true, AlwaysOnTop: true, DisableResize: true,
		BackgroundType:   application.BackgroundTypeTransparent,
		BackgroundColour: application.NewRGBA(0, 0, 0, 0),
	})

	app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
		if scr := app.Screen.GetPrimary(); scr != nil {
			wa := scr.WorkArea
			win.SetPosition(wa.X+wa.Width-220, wa.Y+wa.Height-220)
		}
		time.Sleep(500 * time.Millisecond)
		hwnd := uintptr(win.NativeWindow())
		dpi := uint32(96)
		if r, _, _ := pGetDpiForWindow.Call(hwnd); r != 0 {
			dpi = uint32(r)
		}
		logf("window hwnd=0x%x dpi=%d", hwnd, dpi)
		// interactive rectangle in CSS px: the button and the pet
		const ix, iy, iw, ih = 52, 64, 96, 128
		px := func(v int) int32 { return int32(v * int(dpi) / 96) }
		switch mode {
		case "region":
			rgn, _, _ := pCreateRectRgn.Call(uintptr(px(ix)), uintptr(px(iy)), uintptr(px(ix+iw)), uintptr(px(iy+ih)))
			r, _, e := pSetWindowRgn.Call(hwnd, rgn, 1)
			logf("SetWindowRgn -> %d (%v)", r, e)
		case "poll":
			go func() {
				for range time.Tick(30 * time.Millisecond) {
					var c point
					var wr rect
					pGetCursorPos.Call(uintptr(unsafe.Pointer(&c)))
					pGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&wr)))
					x, y := c.X-wr.L, c.Y-wr.T
					in := x >= px(ix) && x < px(ix+iw) && y >= px(iy) && y < px(iy+ih)
					mu.Lock()
					changed := in != interactive
					interactive = in
					mu.Unlock()
					if changed {
						application.InvokeSync(func() { win.SetIgnoreMouseEvents(!in) })
						logf("poll: cursor %s the pet box -> mouse events %s", map[bool]string{true: "ENTERED", false: "LEFT"}[in], map[bool]string{true: "captured", false: "ignored (click-through)"}[in])
					}
				}
			}()
		default:
			logf("no click-through: the whole 200x200 window takes clicks")
		}
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

// psToast shows a toast through PowerShell's own app id, which needs no registration.
func psToast(title, body string) error {
	esc := func(s string) string { return strings.NewReplacer("'", "''").Replace(s) }
	script := `[Windows.UI.Notifications.ToastNotificationManager, Windows.UI.Notifications, ContentType=WindowsRuntime] | Out-Null
$x = [Windows.UI.Notifications.ToastNotificationManager]::GetTemplateContent([Windows.UI.Notifications.ToastTemplateType]::ToastText02)
$t = $x.GetElementsByTagName('text'); $t.Item(0).AppendChild($x.CreateTextNode('` + esc(title) + `')) | Out-Null; $t.Item(1).AppendChild($x.CreateTextNode('` + esc(body) + `')) | Out-Null
$id = '{1AC14E77-02E7-4E5D-B744-2EB1AE5198B7}\WindowsPowerShell\v1.0\powershell.exe'
[Windows.UI.Notifications.ToastNotificationManager]::CreateToastNotifier($id).Show([Windows.UI.Notifications.ToastNotification]::new($x))`
	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%v: %s", err, out)
	}
	return nil
}
