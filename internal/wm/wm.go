// Package wm moves the dock through the window manager's own command line when the window manager ignores the app's
// request to move itself.
//
// Sway (and other tiling Wayland compositors) place a floating XWayland window themselves and ignore the position the
// app asks for once the window is mapped, so the pet would open in the middle of the screen and the panel would grow
// around it. Sway can be told where to put a window, so the dock does that.
package wm

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

// WMClass is the X11 window class (second part of WM_CLASS) of the dock window.
const WMClass = "Agentchi"

// Kind says which compositor, if any, needs the help.
type Kind int

const (
	None Kind = iota
	Sway
)

// Detect looks at the environment: SWAYSOCK is set by Sway for everything it starts.
func Detect(swaysock string) Kind {
	if swaysock != "" {
		return Sway
	}
	return None
}

// Command returns the program and arguments that move the dock window to x, y (screen pixels), or nil.
func Command(k Kind, x, y int) []string {
	switch k {
	case Sway:
		return []string{"swaymsg", fmt.Sprintf(`[class="%s"] move absolute position %d %d`, WMClass, x, y)}
	}
	return nil
}

// Move runs the command and reports a problem. It gives up after two seconds.
func Move(k Kind, x, y int) error {
	c := Command(k, x, y)
	if c == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, c[0], c[1:]...)
	cmd.Env = os.Environ()
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s: %w: %s", c[0], err, strings.TrimSpace(string(out)))
	}
	return nil
}
