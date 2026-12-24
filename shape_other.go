//go:build !(linux && gtk3) && !windows

package main

import (
	"errors"
	"unsafe"
)

// Click-through needs X11/GTK3 input shapes; elsewhere the whole window takes mouse input.
func setInputShape(unsafe.Pointer, [][4]int) error {
	return errors.New("click-through is not supported here")
}

// setDockHints is only needed on GTK3.
func setDockHints(unsafe.Pointer) {}

// redrawWindow is only needed on GTK3.
func redrawWindow(unsafe.Pointer) {}

// windowDPI is only used on Windows.
func windowDPI(unsafe.Pointer) int { return 0 }
