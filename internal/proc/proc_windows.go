//go:build windows

// Package proc holds small process helpers that differ per OS.
package proc

import (
	"os/exec"
	"syscall"
)

// NoWindow stops a console flashing up when the GUI app starts a console program (ssh, powershell).
func NoWindow(cmd *exec.Cmd) {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.HideWindow = true
	cmd.SysProcAttr.CreationFlags |= 0x08000000 // CREATE_NO_WINDOW
}

// OpenURL starts the desktop's handler for a link (web page or claude://).
func OpenURL(url string) *exec.Cmd {
	cmd := exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", url)
	NoWindow(cmd)
	return cmd
}
