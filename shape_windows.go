//go:build windows

package main

import (
	"errors"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32d          = windows.NewLazySystemDLL("user32.dll")
	gdi32d           = windows.NewLazySystemDLL("gdi32.dll")
	pSetWindowRgn    = user32d.NewProc("SetWindowRgn")
	pGetDpiForWindow = user32d.NewProc("GetDpiForWindow")
	pCreateRectRgn   = gdi32d.NewProc("CreateRectRgn")
	pCombineRgn      = gdi32d.NewProc("CombineRgn")
	pDeleteObject    = gdi32d.NewProc("DeleteObject")
)

const rgnOr = 2

// setInputShape limits the window to the given rectangles (CSS px from its top-left corner). Outside them the window
// neither draws nor takes mouse input, so clicks go to whatever is underneath. This is the Windows counterpart of the
// GTK input shape; phase 0 showed SetWindowRgn gives clean click-through (SetIgnoreMouseEvents leaves a visible frame).
func setInputShape(native unsafe.Pointer, rects [][4]int) error {
	hwnd := uintptr(native)
	if hwnd == 0 {
		return errors.New("no window handle")
	}
	dpi := uintptr(96)
	if r, _, _ := pGetDpiForWindow.Call(hwnd); r != 0 {
		dpi = r
	}
	px := func(v int) uintptr { return uintptr(v * int(dpi) / 96) }
	if len(rects) == 0 { // nothing to show: remove the region so the window is whole again
		pSetWindowRgn.Call(hwnd, 0, 1)
		return nil
	}
	var all uintptr
	for _, r := range rects {
		rg, _, _ := pCreateRectRgn.Call(px(r[0]), px(r[1]), px(r[0]+r[2]), px(r[1]+r[3]))
		if rg == 0 {
			continue
		}
		if all == 0 {
			all = rg
			continue
		}
		pCombineRgn.Call(all, all, rg, rgnOr)
		pDeleteObject.Call(rg)
	}
	if all == 0 {
		return errors.New("cannot build region")
	}
	if r, _, e := pSetWindowRgn.Call(hwnd, all, 1); r == 0 { // on success the system owns the region
		pDeleteObject.Call(all)
		return e
	}
	return nil
}

// setDockHints is only needed on GTK3.
func setDockHints(unsafe.Pointer) {}

// redrawWindow is only needed on GTK3.
func redrawWindow(unsafe.Pointer) {}

// windowDPI is the DPI Windows uses for the window (96 = 100% display scale).
func windowDPI(native unsafe.Pointer) int {
	if native == nil {
		return 0
	}
	r, _, _ := pGetDpiForWindow.Call(uintptr(native))
	return int(r)
}
