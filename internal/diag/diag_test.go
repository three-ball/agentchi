package diag

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLogKeepsNewestLinesInMemory(t *testing.T) {
	l := Open("")
	for i := 0; i < maxLines+20; i++ {
		l.Logf("line %d", i)
	}
	got := l.Lines()
	if len(got) != maxLines || !strings.HasSuffix(got[len(got)-1], fmt.Sprintf("line %d", maxLines+19)) {
		t.Fatalf("kept %d lines, last %q", len(got), got[len(got)-1])
	}
}

func TestNothingIsWrittenUntilDebugIsOn(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "debug.log")
	l := Open(path)
	l.Logf("window event")
	l.Debugf("detail")
	if _, err := os.Stat(path); err == nil {
		t.Fatal("the file exists while debug logging is off")
	}
	l.SetDebug(true)
	l.Logf("second event")
	l.Debugf("detail %d", 1)
	l.SetDebug(false)
	l.Debugf("not written")
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	if !strings.Contains(s, "second event") || !strings.Contains(s, "detail 1") || strings.Contains(s, "window event") || strings.Contains(s, "not written") {
		t.Fatalf("file:\n%s", s)
	}
	if fi, _ := os.Stat(path); fi.Mode().Perm() != 0o600 {
		t.Fatalf("mode %v", fi.Mode())
	}
	if got := strings.Join(l.Lines(), "\n"); strings.Contains(got, "detail") {
		t.Fatalf("Debugf lines must stay out of the in-memory report: %s", got)
	}
}

func TestOpeningABigFileCutsItBackToHalf(t *testing.T) {
	path := filepath.Join(t.TempDir(), "debug.log")
	line := strings.Repeat("x", 99) + "\n"
	if err := os.WriteFile(path, []byte(strings.Repeat(line, 12000)), 0o600); err != nil {
		t.Fatal(err)
	}
	l := Open(path)
	l.SetDebug(true)
	b, _ := os.ReadFile(path)
	if len(b) > maxFileSize || len(b) < maxFileSize/4 || !strings.HasPrefix(string(b), "xxx") {
		t.Fatalf("size %d", len(b))
	}
}

func TestNilLogIsSafe(t *testing.T) {
	var l *Log
	l.Logf("nothing")
	l.Debugf("nothing")
	l.SetDebug(true)
	if l.Lines() != nil || l.Debug() || l.Path() != "" {
		t.Fatal("expected a no-op")
	}
}

func TestWriteWithoutRunningApp(t *testing.T) {
	var sb strings.Builder
	Write(&sb, "1.2.3", nil, fmt.Errorf("connection refused"))
	if !strings.Contains(sb.String(), "1.2.3") || !strings.Contains(sb.String(), "not running") {
		t.Fatal(sb.String())
	}
}
