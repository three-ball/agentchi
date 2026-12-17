// Package session detects the desktop session (X11 or Wayland) and decides which GDK backend the dock uses.
//
// GNOME on Wayland does not let an ordinary app keep its window above the others, put it at a screen position,
// or read where it is. All three work for X11 windows, and GNOME runs those through XWayland. So on a Wayland
// session the dock asks GTK for its X11 backend: the same dock, same window rules, on every desktop.
package session

import "strings"

// Env is the part of the environment that matters here. Fill it from os.Getenv.
type Env struct {
	SessionType    string // XDG_SESSION_TYPE
	WaylandDisplay string // WAYLAND_DISPLAY
	Display        string // DISPLAY
	GdkBackend     string // GDK_BACKEND, if the user already chose
	Override       string // AGENTCHI_BACKEND: "x11", "wayland" or "auto"/empty
	Desktop        string // XDG_CURRENT_DESKTOP
}

// Info says what was found and what to do about it.
type Info struct {
	Wayland bool   // the session is Wayland (native or XWayland)
	Desktop string // e.g. "GNOME", "ubuntu:GNOME"
	Backend string // GDK_BACKEND to set; "" leaves GTK to choose
	Note    string // one line for the log
}

// Detect decides the GDK backend.
func Detect(e Env) Info {
	wayland := strings.EqualFold(e.SessionType, "wayland") || (e.WaylandDisplay != "" && !strings.EqualFold(e.SessionType, "x11"))
	info := Info{Wayland: wayland, Desktop: e.Desktop}
	switch strings.ToLower(e.Override) {
	case "x11":
		info.Backend, info.Note = "x11", "AGENTCHI_BACKEND=x11: using the X11 backend"
		return info
	case "wayland":
		info.Backend, info.Note = "wayland", "AGENTCHI_BACKEND=wayland: using the native Wayland backend (no always-on-top, no saved position)"
		return info
	}
	if e.GdkBackend != "" {
		info.Note = "GDK_BACKEND=" + e.GdkBackend + " is set: leaving it alone"
		return info
	}
	if !wayland {
		return info
	}
	if e.Display == "" {
		info.Note = "Wayland session without XWayland (DISPLAY is empty): the window cannot stay on top or remember its position"
		return info
	}
	info.Backend = "x11"
	info.Note = "Wayland session: using XWayland so the dock can stay on top and keep its position"
	return info
}
