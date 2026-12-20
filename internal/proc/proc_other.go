//go:build !windows

// Package proc holds small process helpers that differ per OS.
package proc

import "os/exec"

// NoWindow does nothing outside Windows.
func NoWindow(*exec.Cmd) {}
