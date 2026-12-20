//go:build windows

package main

import (
	"os"

	"golang.org/x/sys/windows"
)

// The release exe is a GUI program (-H windowsgui): no console window pops up when the dock starts. A command like
// `agentchi hooks install` run from a terminal still needs to print there, so it attaches to the parent's console.
func init() {
	if len(os.Args) < 2 {
		return
	}
	if err := windows.NewLazySystemDLL("kernel32.dll").NewProc("AttachConsole").Find(); err != nil {
		return
	}
	r, _, _ := windows.NewLazySystemDLL("kernel32.dll").NewProc("AttachConsole").Call(^uintptr(0)) // ATTACH_PARENT_PROCESS
	if r == 0 {
		return // started without a console (double click, scheduler): nothing to print to
	}
	if f, err := os.OpenFile("CONOUT$", os.O_WRONLY, 0); err == nil {
		os.Stdout, os.Stderr = f, f
	}
	if f, err := os.OpenFile("CONIN$", os.O_RDONLY, 0); err == nil {
		os.Stdin = f
	}
}
