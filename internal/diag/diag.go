// Package diag helps find display glitches that only show up on some machines: a rolling log of what the app did to
// its window (sizes, positions, input shapes), an optional debug log file, and a report of the setup it runs in.
//
// Nothing here ever records what the agent said or did: no prompts, messages, file names, project names, session ids
// or tokens. Only window geometry, timings, counts and the desktop environment.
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
	maxLines    = 300     // kept in memory and reported
	maxFileSize = 1 << 20 // the debug log is cut back to its newest half past this size
)

// Log keeps the latest window events in memory (always) and, while debug logging is on, also writes every line,
// including the ones from Debugf, to a file so that a glitch can be examined after it happened.
type Log struct {
	mu    sync.Mutex
	path  string
	lines []string
	file  *os.File
	size  int
	debug bool
}

// DefaultPath is ~/.local/state/agentchi/debug.log (or under XDG_STATE_HOME).
func DefaultPath() string {
	dir := os.Getenv("XDG_STATE_HOME")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return ""
		}
		dir = filepath.Join(home, ".local", "state")
	}
	return filepath.Join(dir, "agentchi", "debug.log")
}

// Open returns a log whose debug file is path. Nothing is written to disk until SetDebug(true).
func Open(path string) *Log { return &Log{path: path} }

// Path is where the debug log goes ("" if there is none).
func (l *Log) Path() string {
	if l == nil {
		return ""
	}
	return l.path
}

// SetDebug turns the file on or off. Turning it on appends to the file of earlier runs, cut back to its newest half
// when it is over 1 MB.
func (l *Log) SetDebug(on bool) {
	if l == nil {
		return
	}
	l.mu.Lock()
	if on == l.debug {
		l.mu.Unlock()
		return
	}
	l.debug = on
	if !on {
		if l.file != nil {
			_ = l.file.Close()
			l.file = nil
		}
		l.mu.Unlock()
		l.Logf("debug logging off")
		return
	}
	l.openLocked()
	l.mu.Unlock()
	l.Logf("debug logging on")
}

// Debug says whether debug logging is on.
func (l *Log) Debug() bool {
	if l == nil {
		return false
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.debug
}

func (l *Log) openLocked() {
	if l.path == "" || os.MkdirAll(filepath.Dir(l.path), 0o700) != nil {
		return
	}
	if b, err := os.ReadFile(l.path); err == nil && len(b) > maxFileSize {
		b = b[len(b)/2:]
		if i := strings.IndexByte(string(b), '\n'); i >= 0 {
			b = b[i+1:]
		}
		_ = os.WriteFile(l.path, b, 0o600)
	}
	f, err := os.OpenFile(l.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	l.file = f
	if st, err := f.Stat(); err == nil {
		l.size = int(st.Size())
	}
}

// Logf records one line with the time to the millisecond: in memory always, in the file when debug logging is on.
// A nil Log ignores it.
func (l *Log) Logf(format string, args ...any) {
	if l == nil {
		return
	}
	l.add(fmt.Sprintf(format, args...), true)
}

// Debugf records a line only while debug logging is on (it is for the detail that would flood the report).
func (l *Log) Debugf(format string, args ...any) {
	if l == nil {
		return
	}
	l.mu.Lock()
	on := l.debug
	l.mu.Unlock()
	if on {
		l.add(fmt.Sprintf(format, args...), false)
	}
}

func (l *Log) add(msg string, keep bool) {
	line := time.Now().Format("2006-01-02 15:04:05.000") + " " + msg
	l.mu.Lock()
	defer l.mu.Unlock()
	if keep {
		l.lines = append(l.lines, line)
		if len(l.lines) > maxLines {
			l.lines = l.lines[len(l.lines)-maxLines:]
		}
	}
	if l.file == nil {
		return
	}
	n, _ := l.file.WriteString(line + "\n")
	l.size += n
	if l.size > 2*maxFileSize { // a runaway log: keep the newest half
		_ = l.file.Close()
		l.file = nil
		l.openLocked()
	}
}

// Lines returns the lines kept in memory, oldest first.
func (l *Log) Lines() []string {
	if l == nil {
		return nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]string(nil), l.lines...)
}
