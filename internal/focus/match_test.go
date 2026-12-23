package focus

import "testing"

func TestPick(t *testing.T) {
	wins := []Window{
		{ID: 1, Class: "Agentchi", Inst: "agentchi", Title: "Agentchi"},
		{ID: 2, Class: "Claude", Inst: "claude", Title: "Claude"},
		{ID: 3, Class: "Gnome-terminal", Inst: "gnome-terminal-server", Title: "vienct@mint: ~/work/shop"},
		{ID: 4, Class: "Firefox", Inst: "Navigator", Title: "shop - Claude Code"},
	}
	for _, c := range []struct {
		name string
		t    Target
		id   uint32
		ok   bool
	}{
		{"terminal named after the folder wins", Target{Agent: "claude", Name: "shop"}, 3, true},
		{"otherwise Claude Desktop", Target{Agent: "claude", Name: "blog"}, 2, true},
		{"Codex never opens Claude Desktop", Target{Agent: "codex", Name: "blog"}, 0, false},
		{"the dock itself and browsers are never picked", Target{Agent: "codex", Name: "Agentchi"}, 0, false},
	} {
		w, _, ok := Pick(wins, c.t)
		if ok != c.ok || (ok && w.ID != c.id) {
			t.Errorf("%s: got %d %v, want %d %v", c.name, w.ID, ok, c.id, c.ok)
		}
	}
}

// The class the official claude-desktop .deb gives its window on Linux Mint.
func TestOfficialDesktopClass(t *testing.T) {
	wins := []Window{
		{ID: 1, Class: "Tilix", Inst: "tilix", Title: "vienct@mint: ~"},
		{ID: 2, Class: "com.anthropic.Claude", Inst: "com.anthropic.claude", Title: "Agentchi — Claude"},
	}
	w, kind, ok := Pick(wins, Target{Agent: "claude", Name: "FloatingDock"})
	if !ok || kind != Desktop || w.ID != 2 {
		t.Fatalf("got %d %v %v, want the Claude Desktop window", w.ID, kind, ok)
	}
}
