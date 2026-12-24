package diag

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

// Live is what the running app says about itself (GET /api/diag).
type Live struct {
	Version string   `json:"version"`
	Window  string   `json:"window"` // position and size as GTK reports them
	Home    string   `json:"home"`   // the rectangle of the pet alone
	Asked   string   `json:"asked"`  // size the page asked for last
	Flip    string   `json:"flip"`
	Scale   int      `json:"scale"`
	Page    string   `json:"page,omitempty"` // the page's scale and viewport (Windows)
	Screens []string `json:"screens"`
	Debug   bool     `json:"debug"` // debug logging is on
	LogPath string   `json:"logPath,omitempty"`
	Lines   []string `json:"lines"` // recent window events
}

// envVars are the variables that decide how the window is drawn. Values are shown as they are: none of them holds
// anything private.
var envVars = []string{
	"XDG_SESSION_TYPE", "XDG_CURRENT_DESKTOP", "DESKTOP_SESSION", "WAYLAND_DISPLAY", "GDK_BACKEND", "GDK_SCALE",
	"GDK_DPI_SCALE", "WEBKIT_DISABLE_COMPOSITING_MODE", "WEBKIT_DISABLE_DMABUF_RENDERER", "LIBGL_ALWAYS_SOFTWARE",
	"AGENTCHI_TRAY", "AGENTCHI_DEBUG", "AGENTCHI_REPAINT",
}

// Write prints the report. live is nil when the app is not running.
func Write(w io.Writer, version string, live *Live, liveErr error) {
	p := func(f string, a ...any) { fmt.Fprintf(w, f+"\n", a...) }
	p("agentchi diagnose (no messages, prompts, paths or tokens are included)")
	p("")
	p("agentchi   %s (%s/%s)", version, runtime.GOOS, runtime.GOARCH)
	p("os         %s", osRelease())
	if runtime.GOOS != "windows" {
		p("kernel     %s", strings.TrimSpace(readFile("/proc/sys/kernel/osrelease")))
	}
	for _, v := range envVars {
		if val, ok := os.LookupEnv(v); ok {
			p("env        %s=%s", v, val)
		}
	}
	if runtime.GOOS != "windows" {
		p("gtk3       %s", pkgVersion("gtk+-3.0", "libgtk-3-0"))
		p("webkit     %s", pkgVersion("webkit2gtk-4.1", "libwebkit2gtk-4.1-0"))
	}
	if out := run("xprop", "-root", "_NET_SUPPORTING_WM_CHECK"); out != "" {
		if id := lastField(out); id != "" {
			p("wm         %s", strings.TrimSpace(run("xprop", "-id", id, "_NET_WM_NAME")))
		}
	}
	if out := run("xwininfo", "-root", "-tree"); out != "" {
		p("")
		p("windows named agentchi in the X server (id, title, size and position):")
		n := 0
		for _, l := range strings.Split(out, "\n") {
			if strings.Contains(strings.ToLower(l), "agentchi") {
				p("  %s", strings.TrimSpace(l))
				n++
			}
		}
		if n == 0 {
			p("  none found")
		}
	}
	p("")
	if live == nil {
		p("The app is not running, or it was not reachable: %v", liveErr)
		p("Start it, reproduce the glitch, and run `agentchi diagnose` again while it is on screen.")
		return
	}
	p("app window  %s", live.Window)
	p("pet only    %s", live.Home)
	p("page asked  %s", live.Asked)
	p("flip        %s   pet size %dx", live.Flip, live.Scale)
	if live.Page != "" {
		p("page        %s", live.Page)
	}
	for _, s := range live.Screens {
		p("screen      %s", s)
	}
	p("")
	if live.Debug {
		p("debug logging  on, file %s", tilde(live.LogPath))
	} else {
		p("debug logging  off (Settings > Debug logging, or AGENTCHI_DEBUG=1, writes a file to send with the report)")
	}
	p("")
	p("recent window events (oldest first):")
	for _, l := range live.Lines {
		p("  %s", l)
	}
}

func readFile(p string) string { b, _ := os.ReadFile(p); return string(b) }

func osRelease() string {
	if v := windowsVersion(); v != "" {
		return v
	}
	for _, l := range strings.Split(readFile("/etc/os-release"), "\n") {
		if v, ok := strings.CutPrefix(l, "PRETTY_NAME="); ok {
			return strings.Trim(v, `"`)
		}
	}
	return "unknown"
}

func lastField(s string) string {
	f := strings.Fields(s)
	if len(f) == 0 {
		return ""
	}
	return f[len(f)-1]
}

// run executes a small, read-only helper and returns what it printed ("" if it is missing or fails).
func run(name string, args ...string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, name, args...).Output()
	if err != nil {
		return ""
	}
	return string(out)
}

func pkgVersion(pc, deb string) string {
	if v := strings.TrimSpace(run("pkg-config", "--modversion", pc)); v != "" {
		return v
	}
	if v := strings.TrimSpace(run("dpkg-query", "-W", "-f=${Version}", deb)); v != "" {
		return v
	}
	return "unknown"
}

// tilde shortens the home folder to ~ so a pasted report does not carry the user name.
func tilde(p string) string {
	if home, err := os.UserHomeDir(); err == nil && home != "" && strings.HasPrefix(p, home+"/") {
		return "~" + p[len(home):]
	}
	return p
}
