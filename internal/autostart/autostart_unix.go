//go:build !windows

// Package autostart starts Agentchi when the user logs in, through an XDG autostart entry
// (~/.config/autostart/agentchi.desktop), which GNOME, Cinnamon, KDE, XFCE, MATE and Sway's dex all read.
package autostart

import (
	"bufio"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// Path is the autostart entry of the current user.
func Path() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "autostart", "agentchi.desktop")
}

// Entry returns the text of the autostart file that starts the program at exe.
func Entry(exe string) string {
	return "[Desktop Entry]\nType=Application\nName=Agentchi\nComment=A tiny pet that shows what your AI coding agents are doing\n" +
		"Exec=" + quote(exe) + "\nIcon=agentchi\nTerminal=false\nX-GNOME-Autostart-enabled=true\n"
}

// quote writes a path as one argument of a desktop entry's Exec line.
func quote(p string) string {
	if !strings.ContainsAny(p, " \t\"'\\><~|&;$*?#()`") {
		return p
	}
	r := strings.NewReplacer(`\`, `\\\\`, `"`, `\\"`, "`", "\\\\`", "$", `\\$`)
	return `"` + r.Replace(p) + `"`
}

// Enabled reports whether the entry exists and is not switched off (Hidden=true or X-GNOME-Autostart-enabled=false,
// which desktop settings tools write when the user turns it off there).
func Enabled(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	on := false
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		switch {
		case strings.HasPrefix(line, "Exec="):
			on = true
		case strings.EqualFold(line, "Hidden=true"), strings.EqualFold(line, "X-GNOME-Autostart-enabled=false"):
			return false
		}
	}
	return on
}

// Set switches the entry on (writing it to start exe) or off (removing it).
func Set(path, exe string, on bool) error {
	if path == "" {
		return errors.New("no config folder")
	}
	if !on {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(Entry(exe)), 0o644)
}

// Exe is the command the entry should run: "agentchi" when the program was installed on the PATH (the .deb), the
// absolute path otherwise.
func Exe() string {
	exe, err := os.Executable()
	if err != nil {
		return "agentchi"
	}
	if p, err := filepath.EvalSymlinks(exe); err == nil {
		exe = p
	}
	if filepath.Dir(exe) == "/usr/bin" {
		return "agentchi"
	}
	return exe
}
