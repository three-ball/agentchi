// Package diag helps find display glitches that only show up on some machines: a rolling log of what the app did to
// its window (sizes, positions, input shapes) and a report of the setup it runs in.
//
// Nothing here ever records what the agent said or did: no prompts, messages, file names, project names or tokens.
// Only window geometry, timings and the desktop environment.
package diag

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	maxLines    = 300       // kept in memory and reported
	maxFileSize = 128 << 10 // the log file is cut back to its newest half past this size
)

// Log is a ring buffer of recent window events, mirrored to a file so a glitch can be examined after a restart.
type Log struct {
	mu    sync.Mutex
	lines []string
	file  *os.File
}

// DefaultPath is ~/.local/state/agentchi/window.log (or under XDG_STATE_HOME).
func DefaultPath() string {
	dir := os.Getenv("XDG_STATE_HOME")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return ""
		}
		dir = filepath.Join(home, ".local", "state")
	}
	return filepath.Join(dir, "agentchi", "window.log")
}

// Open returns a log that also appends to path. A path that cannot be written is not an error: the log then only
// lives in memory.
func Open(path string) *Log {
	l := &Log{}
	if path == "" {
		return l
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return l
	}
	if b, err := os.ReadFile(path); err == nil && len(b) > maxFileSize {
		b = b[len(b)/2:]
		if i := strings.IndexByte(string(b), '\n'); i >= 0 {
			b = b[i+1:]
		}
		_ = os.WriteFile(path, b, 0o644)
	}
	if f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644); err == nil {
		l.file = f
	}
	return l
}

// Logf records one line with the time to the millisecond. A nil Log ignores it.
func (l *Log) Logf(format string, args ...any) {
	if l == nil {
		return
	}
	line := time.Now().Format("15:04:05.000") + " " + fmt.Sprintf(format, args...)
	l.mu.Lock()
	defer l.mu.Unlock()
	l.lines = append(l.lines, line)
	if len(l.lines) > maxLines {
		l.lines = l.lines[len(l.lines)-maxLines:]
	}
	if l.file != nil {
		_, _ = l.file.WriteString(line + "\n")
	}
}

// Lines returns the recorded lines, oldest first.
func (l *Log) Lines() []string {
	if l == nil {
		return nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]string(nil), l.lines...)
}
