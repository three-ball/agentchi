// Package focus raises the window an agent session runs in: Claude Desktop, or the terminal or editor that shows
// the session's folder. It only sees X11 windows (on Wayland: XWayland ones), so on a compositor without a way to
// raise another app's window it reports that nothing was found instead of pretending.
package focus

import "strings"

// Window is a top-level window as the window manager lists it.
type Window struct {
	ID            uint32
	Class, Inst   string // WM_CLASS
	Title         string
	Active, Other bool
}

// Target describes the session to jump to.
type Target struct {
	ID    string // the session id the hooks report
	Agent string // "claude" or "codex"
	Name  string // the session's folder name
	CWD   string
}

// Kind says what a window is.
type Kind int

const (
	NotAgent Kind = iota
	Desktop       // Claude Desktop
	Terminal      // a terminal emulator or an editor with a terminal
)

// desktops are the WM_CLASS names of Claude Desktop, lower case. The official Linux package uses its app id.
var desktops = []string{"com.anthropic.claude", "claude-desktop", "claude"}

var terminals = []string{
	"gnome-terminal", "x-terminal-emulator", "xterm", "uxterm", "konsole", "kitty", "alacritty", "wezterm", "tilix",
	"terminator", "xfce4-terminal", "mate-terminal", "lxterminal", "qterminal", "ghostty", "foot", "urxvt", "st-256color",
	"cool-retro-term", "terminology", "sakura", "guake", "tilda", "hyper", "tabby", "warp", "rio", "contour",
	"code", "code-oss", "vscodium", "cursor", "windsurf", "zed", "jetbrains", "idea", "pycharm", "goland", "webstorm",
}

// Classify decides what win is.
func Classify(w Window) Kind {
	c, i := strings.ToLower(w.Class), strings.ToLower(w.Inst)
	if c == "agentchi" {
		return NotAgent
	}
	for _, d := range desktops {
		if c == d || i == d {
			return Desktop
		}
	}
	for _, t := range terminals {
		if strings.Contains(c, t) || strings.Contains(i, t) {
			return Terminal
		}
	}
	return NotAgent
}

// Pick chooses the window to raise, or reports that there is none. A terminal or editor whose title names the
// session's folder wins (it shows that very session); then Claude Desktop (the app, not necessarily the session).
func Pick(wins []Window, t Target) (Window, Kind, bool) {
	var (
		bestTerm, bestDesk Window
		termHit, deskHit   bool
	)
	name := strings.ToLower(t.Name)
	for _, w := range wins {
		switch Classify(w) {
		case Terminal:
			if name != "" && strings.Contains(strings.ToLower(w.Title), name) && !termHit {
				bestTerm, termHit = w, true
			}
		case Desktop:
			// Codex has a desktop app window only as the ChatGPT app (Windows); Claude sessions never go there.
			if (t.Agent == "codex") == isCodexApp(w) && !deskHit {
				bestDesk, deskHit = w, true
			}
		}
	}
	switch {
	case termHit:
		return bestTerm, Terminal, true
	case deskHit:
		return bestDesk, Desktop, true
	}
	return Window{}, NotAgent, false
}

// isCodexApp reports whether w is the desktop app that hosts Codex.
func isCodexApp(w Window) bool { return strings.EqualFold(w.Class, "chatgpt") }
