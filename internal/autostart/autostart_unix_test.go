//go:build !windows

package autostart

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSetAndEnabled(t *testing.T) {
	p := filepath.Join(t.TempDir(), "autostart", "agentchi.desktop")
	if Enabled(p) {
		t.Fatal("enabled before it exists")
	}
	if err := Set(p, "/opt/my agentchi/agentchi", true); err != nil {
		t.Fatal(err)
	}
	if !Enabled(p) {
		t.Fatal("not enabled after Set(true)")
	}
	b, _ := os.ReadFile(p)
	if !strings.Contains(string(b), `Exec="/opt/my agentchi/agentchi"`) {
		t.Fatalf("path with a space is not quoted:\n%s", b)
	}
	if err := Set(p, "", false); err != nil || Enabled(p) {
		t.Fatalf("Set(false): %v, enabled %v", err, Enabled(p))
	}
	if err := Set(p, "", false); err != nil {
		t.Fatalf("switching off twice: %v", err)
	}
}

func TestDisabledByDesktopSettings(t *testing.T) {
	p := filepath.Join(t.TempDir(), "a.desktop")
	os.WriteFile(p, []byte("[Desktop Entry]\nExec=agentchi\nX-GNOME-Autostart-enabled=false\n"), 0o644)
	if Enabled(p) {
		t.Fatal("an entry switched off by the desktop counts as enabled")
	}
}
