//go:build !windows

// Package proc holds small process helpers that differ per OS.
package proc

import "os/exec"

// NoWindow does nothing outside Windows.
func NoWindow(*exec.Cmd) {}

// OpenURL starts the desktop's handler for a link.
func OpenURL(url string) *exec.Cmd { return exec.Command("xdg-open", url) }
