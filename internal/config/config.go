// Package config remembers where the pet window was left.
package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Anchor is the bottom-right corner of the window in screen pixels. The
// window grows up and to the left from this point, so the pet never moves
// when the panel opens.
type Anchor struct {
	Right  int `json:"right"`
	Bottom int `json:"bottom"`
}

// DefaultPath is ~/.config/agentchi/window.json (or the OS equivalent).
func DefaultPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "agentchi", "window.json")
}

// Load returns the saved anchor, or ok=false when there is none.
func Load(path string) (a Anchor, ok bool) {
	if path == "" {
		return a, false
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return a, false
	}
	if json.Unmarshal(b, &a) != nil || a.Right == 0 || a.Bottom == 0 {
		return Anchor{}, false
	}
	return a, true
}

// Save writes the anchor, creating the folder if needed.
func Save(path string, a Anchor) error {
	if path == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, _ := json.Marshal(a)
	return os.WriteFile(path, b, 0o644)
}
