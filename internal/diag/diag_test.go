package diag

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLogKeepsNewestLinesAndWritesFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "window.log")
	l := Open(path)
	for i := 0; i < maxLines+20; i++ {
		l.Logf("line %d", i)
	}
	got := l.Lines()
	if len(got) != maxLines || !strings.HasSuffix(got[len(got)-1], fmt.Sprintf("line %d", maxLines+19)) {
		t.Fatalf("kept %d lines, last %q", len(got), got[len(got)-1])
	}
	b, err := os.ReadFile(path)
	if err != nil || strings.Count(string(b), "\n") != maxLines+20 {
		t.Fatalf("file: %v, %d lines", err, strings.Count(string(b), "\n"))
	}
}

func TestOpenCutsBigFileBackToHalf(t *testing.T) {
	path := filepath.Join(t.TempDir(), "window.log")
	line := strings.Repeat("x", 99) + "\n"
	if err := os.WriteFile(path, []byte(strings.Repeat(line, 2000)), 0o644); err != nil {
		t.Fatal(err)
	}
	Open(path)
	b, _ := os.ReadFile(path)
	if len(b) > maxFileSize || len(b) < maxFileSize/4 || !strings.HasPrefix(string(b), "xxx") {
		t.Fatalf("size %d", len(b))
	}
}

func TestNilLogIsSafe(t *testing.T) {
	var l *Log
	l.Logf("nothing")
	if l.Lines() != nil {
		t.Fatal("expected nil")
	}
}

func TestWriteWithoutRunningApp(t *testing.T) {
	var sb strings.Builder
	Write(&sb, "1.2.3", nil, fmt.Errorf("connection refused"))
	if !strings.Contains(sb.String(), "1.2.3") || !strings.Contains(sb.String(), "not running") {
		t.Fatal(sb.String())
	}
}
