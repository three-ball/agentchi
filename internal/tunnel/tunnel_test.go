package tunnel

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestArgs(t *testing.T) {
	a := strings.Join(Args("me@box", 47821, "127.0.0.1:47821"), " ")
	for _, want := range []string{"-N", "BatchMode=yes", "ExitOnForwardFailure=yes", "-R 127.0.0.1:47821:127.0.0.1:47821", "me@box"} {
		if !strings.Contains(a, want) {
			t.Errorf("args %q missing %q", a, want)
		}
	}
}

// A fake ssh that records each start and exits at once: Run must retry.
func TestRunReconnects(t *testing.T) {
	dir := t.TempDir()
	log := filepath.Join(dir, "starts")
	fake := filepath.Join(dir, "ssh")
	script := "#!/bin/sh\necho start >> " + log + "\necho 'boom: connection refused' >&2\nexit 255\n"
	if err := os.WriteFile(fake, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	var logged atomic.Int32
	m := &Manager{SSH: fake, LocalAddr: "127.0.0.1:1", BackoffMin: 20 * time.Millisecond, BackoffMax: 40 * time.Millisecond,
		Logf: func(string, ...any) { logged.Add(1) }}
	ctx, cancel := context.WithTimeout(context.Background(), 400*time.Millisecond)
	defer cancel()
	m.Run(ctx, "box", 47821)
	b, _ := os.ReadFile(log)
	if n := strings.Count(string(b), "start"); n < 3 {
		t.Fatalf("ssh started %d times, want at least 3", n)
	}
	st := m.Statuses()
	if len(st) != 1 || st[0].Up {
		t.Fatalf("status = %+v", st)
	}
	if !strings.Contains(st[0].LastErr, "connection refused") && st[0].LastErr != "stopped" {
		t.Fatalf("LastErr = %q", st[0].LastErr)
	}
}
