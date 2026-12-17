package main

import (
	"embed"
	"fmt"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/three-ball/agentchi/internal/state"
	"github.com/three-ball/agentchi/internal/tunnel"
)

// Tray icons from the design kit: one per pet state (24 px; 22 px also lives in packaging/icons).
//
//go:embed packaging/icons/tray_*_24.png
var trayIcons embed.FS

var trayText = map[string]map[string]string{
	"vi": {"need": "Cần bạn", "error": "Lỗi", "working": "Đang làm", "done": "Xong", "sleep": "Ngủ",
		"none": "Chưa có phiên nào", "sessions": "%d phiên", "show": "Hiện Mochi", "hide": "Ẩn Mochi", "quit": "Thoát Agentchi",
		"ssh": "SSH: %d/%d thông"},
	"en": {"need": "Needs you", "error": "Error", "working": "Working", "done": "Done", "sleep": "Idle",
		"none": "No sessions yet", "sessions": "%d sessions", "show": "Show Mochi", "hide": "Hide Mochi", "quit": "Quit Agentchi",
		"ssh": "SSH: %d/%d up"},
}

// trayStatus is what the tray shows; it is rebuilt from the store twice a second.
type trayStatus struct {
	top      string
	sessions int
	tunUp    int
	tunTotal int
	visible  bool
}

// summary is the tooltip and the first (disabled) menu line.
func (s trayStatus) summary(t map[string]string) string {
	if s.sessions == 0 {
		return "Agentchi · " + t["none"]
	}
	return "Agentchi · " + t[s.top] + " · " + fmt.Sprintf(t["sessions"], s.sessions)
}

func statusOf(store *state.Store, tunnels []tunnel.Status, visible bool) trayStatus {
	snap := store.Snapshot()
	st := trayStatus{top: snap.Top, sessions: len(snap.Sessions), tunTotal: len(tunnels), visible: visible}
	for _, t := range tunnels {
		if t.State == "up" {
			st.tunUp++
		}
	}
	return st
}

// startTray adds the system tray icon. The icon follows the pet state; the left click shows or hides the pet and the
// menu has the session summary, the tunnel summary, show/hide and quit. Call it after the app started.
func startTray(app *application.App, win *application.WebviewWindow, store *state.Store, tm *tunnel.Manager, lang string, showHide func(show bool)) {
	t := trayText[lang]
	if t == nil {
		t = trayText["en"]
	}
	icon := func(top string) []byte {
		b, err := trayIcons.ReadFile("packaging/icons/tray_" + top + "_24.png")
		if err != nil {
			b, _ = trayIcons.ReadFile("packaging/icons/tray_sleep_24.png")
		}
		return b
	}

	var mu sync.Mutex
	visible := true
	toggle := func() {
		mu.Lock()
		visible = !visible
		v := visible
		mu.Unlock()
		showHide(v)
	}

	tray := app.SystemTray.New()
	tray.SetLabel("Agentchi")
	tray.SetIcon(icon("sleep"))
	menu := app.NewMenu()
	head := menu.Add(t["none"]).SetEnabled(false)
	tun := menu.Add("").SetEnabled(false).SetHidden(true)
	menu.AddSeparator()
	toggleItem := menu.Add(t["hide"])
	toggleItem.OnClick(func(*application.Context) { toggle() })
	menu.AddSeparator()
	menu.Add(t["quit"]).OnClick(func(*application.Context) { app.Quit() })
	tray.SetMenu(menu)
	tray.OnClick(toggle)
	tray.Run()

	go func() {
		var last trayStatus
		first := true
		for range time.Tick(500 * time.Millisecond) {
			mu.Lock()
			v := visible
			mu.Unlock()
			st := statusOf(store, tm.Statuses(), v)
			if !first && st == last {
				continue
			}
			if first || st.top != last.top {
				tray.SetIcon(icon(st.top))
			}
			tray.SetTooltip(st.summary(t))
			head.SetLabel(st.summary(t))
			tun.SetHidden(st.tunTotal == 0)
			if st.tunTotal > 0 {
				tun.SetLabel(fmt.Sprintf(t["ssh"], st.tunUp, st.tunTotal))
			}
			if st.visible {
				toggleItem.SetLabel(t["hide"])
			} else {
				toggleItem.SetLabel(t["show"])
			}
			tray.SetMenu(menu) // republish the labels
			last, first = st, false
		}
	}()
}
