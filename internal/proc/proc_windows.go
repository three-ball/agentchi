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
