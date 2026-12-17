// Package config remembers where the pet window was left.
package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Anchor is the bottom-right corner of the window in screen pixels. The
// window grows up and to the left from this point, so the pet never moves
// when the panel opens.
type Anchor struct {
	Right  int `json:"right"`
	Bottom int `json:"bottom"`
}

// DefaultPath is ~/.config/agentchi/window.json (or the OS equivalent).
func DefaultPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "agentchi", "window.json")
}

// Load returns the saved anchor, or ok=false when there is none.
func Load(path string) (a Anchor, ok bool) {
	if path == "" {
		return a, false
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return a, false
	}
	if json.Unmarshal(b, &a) != nil || a.Right == 0 || a.Bottom == 0 {
		return Anchor{}, false
	}
	return a, true
}

// Save writes the anchor, creating the folder if needed.
func Save(path string, a Anchor) error {
	if path == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, _ := json.Marshal(a)
	return os.WriteFile(path, b, 0o644)
}

// Host is a remote machine whose hooks reach Agentchi through an SSH reverse tunnel.
type Host struct {
	SSH        string `json:"ssh"`                   // anything `ssh` accepts: alias, user@host, ...
	RemotePort int    `json:"remote_port,omitempty"` // port on the remote loopback, default 47821
}

// Port returns the remote port to listen on.
func (h Host) Port(def int) int {
	if h.RemotePort > 0 {
		return h.RemotePort
	}
	return def
}

// HostsPath is ~/.config/agentchi/hosts.json next to the window config.
func HostsPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "agentchi", "hosts.json")
}

// LoadHosts returns the configured remote hosts (none if the file is missing).
func LoadHosts(path string) ([]Host, error) {
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) || path == "" {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var f struct {
		Hosts []Host `json:"hosts"`
	}
	if err := json.Unmarshal(b, &f); err != nil {
		return nil, err
	}
	return f.Hosts, nil
}

// SaveHosts writes the host list.
func SaveHosts(path string, hosts []Host) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, _ := json.MarshalIndent(struct {
		Hosts []Host `json:"hosts"`
	}{hosts}, "", "  ")
	return os.WriteFile(path, append(b, '\n'), 0o644)
}

// AddHost adds ssh to the list if it is not there yet.
func AddHost(hosts []Host, ssh string) ([]Host, bool) {
	for _, h := range hosts {
		if h.SSH == ssh {
			return hosts, false
		}
	}
	return append(hosts, Host{SSH: ssh}), true
}

// RemoveHost drops ssh from the list.
func RemoveHost(hosts []Host, ssh string) ([]Host, bool) {
	var out []Host
	for _, h := range hosts {
		if h.SSH != ssh {
			out = append(out, h)
		}
	}
	return out, len(out) != len(hosts)
}

// Area is a rectangle of usable screen space (a monitor's work area).
type Area struct{ X, Y, W, H int }

// Clamp moves anchor a so a w×h window stays fully inside the area nearest to
// the window's centre. With no areas it returns a unchanged.
func Clamp(a Anchor, w, h int, areas []Area) Anchor {
	if len(areas) == 0 {
		return a
	}
	cx, cy := a.Right-w/2, a.Bottom-h/2
	best, bestD := areas[0], -1
	for _, r := range areas {
		dx := max(r.X-cx, 0, cx-(r.X+r.W))
		dy := max(r.Y-cy, 0, cy-(r.Y+r.H))
		if d := dx*dx + dy*dy; bestD < 0 || d < bestD {
			best, bestD = r, d
		}
	}
	a.Right = min(max(a.Right, best.X+w), best.X+best.W)
	a.Bottom = min(max(a.Bottom, best.Y+h), best.Y+best.H)
	return a
}
