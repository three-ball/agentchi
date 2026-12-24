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
	// Look before attaching: AttachConsole fills in handles of its own.
	hadIn, hadOut, hadErr := usable(windows.STD_INPUT_HANDLE), usable(windows.STD_OUTPUT_HANDLE), usable(windows.STD_ERROR_HANDLE)
	if err := windows.NewLazySystemDLL("kernel32.dll").NewProc("AttachConsole").Find(); err != nil {
		return
	}
	r, _, _ := windows.NewLazySystemDLL("kernel32.dll").NewProc("AttachConsole").Call(^uintptr(0)) // ATTACH_PARENT_PROCESS
	if r == 0 {
		return // started without a console (double click, scheduler): nothing to print to
	}
	// A redirected or piped stream (`> file`, `| Out-String`) already works: only fill in the missing ones.
	if !hadOut || !hadErr {
		if f, err := os.OpenFile("CONOUT$", os.O_WRONLY, 0); err == nil {
			if !hadOut {
				os.Stdout = f
			}
			if !hadErr {
				os.Stderr = f
			}
		}
	}
	if !hadIn {
		if f, err := os.OpenFile("CONIN$", os.O_RDONLY, 0); err == nil {
			os.Stdin = f
		}
	}
}

// usable reports whether the standard handle points at a real file, pipe or console.
func usable(std uint32) bool {
	h, err := windows.GetStdHandle(std)
	if err != nil || h == 0 || h == windows.InvalidHandle {
		return false
	}
	t, err := windows.GetFileType(h)
	return err == nil && t != windows.FILE_TYPE_UNKNOWN
}
