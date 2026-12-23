package main

import (
	"embed"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/three-ball/agentchi/internal/config"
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
		"ssh": "SSH: %d/%d thông", "lang": "Ngôn ngữ", "size": "Cỡ thú cưng", "small": "Nhỏ (2x)", "medium": "Vừa (3x)", "large": "Lớn (4x)", "xl": "Rất lớn (5x)", "xxl": "Khổng lồ (6x)",
		"theme": "Giao diện", "sound": "Âm thanh 8-bit", "off": "Tắt", "low": "Nhỏ", "mid": "Vừa", "high": "Lớn",
		"settings": "Cài đặt…", "version": "Phiên bản %s", "check": "Kiểm tra bản mới"},
	"en": {"need": "Needs you", "error": "Error", "working": "Working", "done": "Done", "sleep": "Idle",
		"none": "No sessions yet", "sessions": "%d sessions", "show": "Show Mochi", "hide": "Hide Mochi", "quit": "Quit Agentchi",
		"ssh": "SSH: %d/%d up", "lang": "Language", "size": "Pet size", "small": "Small (2x)", "medium": "Medium (3x)", "large": "Large (4x)", "xl": "Extra large (5x)", "xxl": "Huge (6x)",
		"theme": "Theme", "sound": "8-bit sound", "off": "Off", "low": "Low", "mid": "Medium", "high": "High",
		"settings": "Settings…", "version": "Version %s", "check": "Check for updates"},
}

// trayStatus is what the tray shows; it is rebuilt from the store twice a second.
type trayStatus struct {
	top      string
	sessions int
	tunUp    int
	tunTotal int
	visible  bool
	lang     string // language in use
	choice   string // language picked in the menu ("" = automatic)
	scale    int
	theme    string
	sound    string
}

// summary is the tooltip and the first (disabled) menu line.
func (s trayStatus) summary(t map[string]string) string {
	if s.sessions == 0 {
		return "Agentchi · " + t["none"]
	}
	return "Agentchi · " + t[s.top] + " · " + fmt.Sprintf(t["sessions"], s.sessions)
}

func statusOf(store *state.Store, tunnels []tunnel.Status, visible bool, lang string, st config.Settings) trayStatus {
	snap := store.Snapshot()
	ts := trayStatus{top: snap.Top, sessions: len(snap.Sessions), tunTotal: len(tunnels), visible: visible,
		lang: lang, choice: st.Lang, scale: st.Scale, theme: st.Theme, sound: st.Sound}
	for _, t := range tunnels {
		if t.State == "up" {
			ts.tunUp++
		}
	}
	return ts
}

// trayOps connects the tray to the app's settings.
type trayOps struct {
	lang         func() string
	settings     func() config.Settings
	set          func(config.Settings)
	openSettings func() // ask the pet to open its settings panel
	version      string
	checkUpdate  func() // the user asked for a check; nil when this build never checks
}

// startTray adds the system tray icon. The icon follows the pet state. A StatusNotifier host sends the left click to
// the app and shows the menu itself on right click (the protocol has no way for an app to open it), so the left click
// shows Mochi and opens the settings panel next to it, and the menu has the same choices: language and pet size,
// plus the session and tunnel summary, show/hide and quit. Call it after the app started.
func startTray(app *application.App, store *state.Store, tm *tunnel.Manager, o trayOps, showHide func(show bool)) {
	text := func() map[string]string {
		if t := trayText[o.lang()]; t != nil {
			return t
		}
		return trayText["en"]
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
	setVisible := func(v bool) {
		mu.Lock()
		changed := visible != v
		visible = v
		mu.Unlock()
		if changed {
			showHide(v)
		}
	}
	toggle := func() {
		mu.Lock()
		v := !visible
		mu.Unlock()
		setVisible(v)
	}

	tray := app.SystemTray.New()
	tray.SetLabel("Agentchi")
	tray.SetIcon(icon("sleep"))
	// The menu is built again when the language changes: a submenu's title cannot be changed afterwards.
	var (
		menu                                          *application.Menu
		head, tun, settingsItem, toggleItem, quitItem *application.MenuItem
		langs                                         map[string]*application.MenuItem
		sizes                                         map[int]*application.MenuItem
		themes, sounds                                map[string]*application.MenuItem
	)
	build := func(t map[string]string) {
		menu = app.NewMenu()
		head = menu.Add("").SetEnabled(false)
		tun = menu.Add("").SetEnabled(false).SetHidden(true)
		menu.AddSeparator()
		settingsItem = menu.Add(t["settings"])
		settingsItem.OnClick(func(*application.Context) { setVisible(true); o.openSettings() })
		langMenu := menu.AddSubmenu(t["lang"])
		langs = map[string]*application.MenuItem{}
		for _, l := range []struct{ code, name string }{{"vi", "Tiếng Việt"}, {"en", "English"}} {
			code := l.code
			langs[code] = langMenu.AddCheckbox(l.name, false)
			langs[code].OnClick(func(*application.Context) {
				s := o.settings()
				s.Lang = code
				o.set(s)
			})
		}
		sizeMenu := menu.AddSubmenu(t["size"])
		sizes = map[int]*application.MenuItem{}
		for _, sc := range []struct {
			scale int
			key   string
		}{{2, "small"}, {3, "medium"}, {4, "large"}, {5, "xl"}, {6, "xxl"}} {
			scale := sc.scale
			sizes[scale] = sizeMenu.AddCheckbox(t[sc.key], false)
			sizes[scale].OnClick(func(*application.Context) {
				s := o.settings()
				s.Scale = scale
				o.set(s)
			})
		}
		themeMenu := menu.AddSubmenu(t["theme"])
		themes = map[string]*application.MenuItem{}
		for _, name := range config.Themes {
			name := name
			themes[name] = themeMenu.AddCheckbox(strings.ToUpper(name[:1])+name[1:], false)
			themes[name].OnClick(func(*application.Context) {
				s := o.settings()
				s.Theme = name
				o.set(s)
			})
		}
		soundMenu := menu.AddSubmenu(t["sound"])
		sounds = map[string]*application.MenuItem{}
		for _, level := range config.Sounds {
			level := level
			sounds[level] = soundMenu.AddCheckbox(t[level], false)
			sounds[level].OnClick(func(*application.Context) {
				s := o.settings()
				s.Sound = level
				o.set(s)
			})
		}
		menu.AddSeparator()
		menu.Add(fmt.Sprintf(t["version"], o.version)).SetEnabled(false)
		if o.checkUpdate != nil {
			menu.Add(t["check"]).OnClick(func(*application.Context) { go o.checkUpdate() })
		}
		menu.AddSeparator()
		toggleItem = menu.Add("")
		toggleItem.OnClick(func(*application.Context) { toggle() })
		quitItem = menu.Add(t["quit"])
		quitItem.OnClick(func(*application.Context) { app.Quit() })
	}
	build(text())
	tray.SetMenu(menu)
	tray.OnClick(func() { setVisible(true); o.openSettings() })
	tray.Run()

	go func() {
		var last trayStatus
		first := true
		for range time.Tick(500 * time.Millisecond) {
			mu.Lock()
			v := visible
			mu.Unlock()
			st := statusOf(store, tm.Statuses(), v, o.lang(), o.settings())
			if !first && st == last {
				continue
			}
			t := text()
			if !first && st.lang != last.lang {
				build(t)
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
			for code, it := range langs {
				it.SetChecked(code == st.lang)
			}
			for scale, it := range sizes {
				it.SetChecked(scale == st.scale)
			}
			for name, it := range themes {
				it.SetChecked(name == st.theme)
			}
			for level, it := range sounds {
				it.SetChecked(level == st.sound)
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
