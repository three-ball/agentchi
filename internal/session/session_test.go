package session

import "testing"

func TestDetect(t *testing.T) {
	cases := []struct {
		name    string
		env     Env
		wayland bool
		backend string
	}{
		{"x11 session", Env{SessionType: "x11", Display: ":0"}, false, ""},
		{"no session info", Env{}, false, ""},
		{"gnome wayland", Env{SessionType: "wayland", WaylandDisplay: "wayland-0", Display: ":0"}, true, "x11"},
		{"wayland, only WAYLAND_DISPLAY", Env{WaylandDisplay: "wayland-0", Display: ":1"}, true, "x11"},
		{"x11 session with stale WAYLAND_DISPLAY", Env{SessionType: "x11", WaylandDisplay: "wayland-0", Display: ":0"}, false, ""},
		{"wayland without xwayland", Env{SessionType: "wayland", WaylandDisplay: "wayland-0"}, true, ""},
		{"user chose GDK_BACKEND", Env{SessionType: "wayland", Display: ":0", GdkBackend: "wayland"}, true, ""},
		{"override x11 on x11", Env{SessionType: "x11", Override: "x11"}, false, "x11"},
		{"override wayland", Env{SessionType: "wayland", Display: ":0", Override: "Wayland"}, true, "wayland"},
		{"override auto", Env{SessionType: "wayland", Display: ":0", Override: "auto"}, true, "x11"},
	}
	for _, c := range cases {
		got := Detect(c.env)
		if got.Wayland != c.wayland || got.Backend != c.backend {
			t.Errorf("%s: got wayland=%v backend=%q (%s), want %v %q", c.name, got.Wayland, got.Backend, got.Note, c.wayland, c.backend)
		}
	}
}
