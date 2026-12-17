//go:build linux && gtk3

package main

/*
#cgo pkg-config: gtk+-3.0
#include <gtk/gtk.h>

// Only the given rectangles (x, y, w, h, ...) of the window take mouse input;
// everywhere else clicks fall through to whatever is below. n == 0 restores
// the whole window. Returns 0 when the window is not on screen yet.
static int set_input_shape(void *win, int *r, int n) {
	GdkWindow *gw = gtk_widget_get_window(GTK_WIDGET(win));
	if (!gw) return 0;
	if (n == 0) {
		gdk_window_input_shape_combine_region(gw, NULL, 0, 0);
		return 1;
	}
	cairo_region_t *reg = cairo_region_create();
	for (int i = 0; i < n; i++) {
		cairo_rectangle_int_t rc = { r[4*i], r[4*i+1], r[4*i+2], r[4*i+3] };
		cairo_region_union_rectangle(reg, &rc);
	}
	gdk_window_input_shape_combine_region(gw, reg, 0, 0);
	cairo_region_destroy(reg);
	return 1;
}

// Dock behaviour for desktops that do not give a plain window these by itself (GNOME): visible on every
// workspace, kept above other windows, and left out of the taskbar and Alt+Tab.
static void set_dock_hints(void *win) {
	GtkWindow *w = GTK_WINDOW(win);
	gtk_window_stick(w);
	gtk_window_set_keep_above(w, TRUE);
	gtk_window_set_skip_taskbar_hint(w, TRUE);
	gtk_window_set_skip_pager_hint(w, TRUE);
}
*/
import "C"

import (
	"errors"
	"unsafe"
)

// setInputShape must run on the GTK main thread. win is the GtkWindow.
func setInputShape(win unsafe.Pointer, rects [][4]int) error {
	if win == nil {
		return errors.New("no window yet")
	}
	var p *C.int
	if len(rects) > 0 {
		flat := make([]C.int, 0, 4*len(rects))
		for _, r := range rects {
			flat = append(flat, C.int(r[0]), C.int(r[1]), C.int(r[2]), C.int(r[3]))
		}
		p = &flat[0]
	}
	if C.set_input_shape(win, p, C.int(len(rects))) == 0 {
		return errors.New("window is not realized yet")
	}
	return nil
}

// setDockHints must run on the GTK main thread. win is the GtkWindow.
func setDockHints(win unsafe.Pointer) {
	if win != nil {
		C.set_dock_hints(win)
	}
}
