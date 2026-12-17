package tunnel

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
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
	if len(st) != 1 || st[0].State == Up {
		t.Fatalf("status = %+v", st)
	}
	if !strings.Contains(st[0].LastErr, "connection refused") && st[0].LastErr != "stopped" {
		t.Fatalf("LastErr = %q", st[0].LastErr)
	}
}

type alerts struct {
	mu  sync.Mutex
	log []string
}

func (a *alerts) add(host string, up bool, e string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.log = append(a.log, fmt.Sprintf("%s up=%v %s", host, up, e))
}

func (a *alerts) get() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return append([]string(nil), a.log...)
}

// A drop shorter than DownGrace stays silent; a longer one alerts once, and the
// recovery alerts once.
func TestAlertDebounce(t *testing.T) {
	a := &alerts{}
	m := &Manager{DownGrace: 60 * time.Millisecond, OnAlert: a.add}

	m.set("h", Connecting, "")
	m.set("h", Up, "")
	m.set("h", Down, "reset")
	m.set("h", Connecting, "reset")
	m.set("h", Up, "") // back within the grace period
	time.Sleep(120 * time.Millisecond)
	if got := a.get(); len(got) != 0 {
		t.Fatalf("flap alerted: %v", got)
	}
	if s := m.Statuses()[0]; s.Reconnects != 1 || s.State != Up || s.Alerted {
		t.Fatalf("status = %+v", s)
	}

	m.set("h", Down, "refused")
	m.set("h", Connecting, "refused") // flapping inside an outage must not re-arm or re-alert
	m.set("h", Down, "refused")
	time.Sleep(120 * time.Millisecond)
	if got := a.get(); len(got) != 1 || got[0] != "h up=false refused" {
		t.Fatalf("alerts = %v", got)
	}
	if !m.Statuses()[0].Alerted {
		t.Fatal("Alerted not set during outage")
	}
	m.set("h", Up, "")
	if got := a.get(); len(got) != 2 || got[1] != "h up=true " || m.Statuses()[0].Alerted {
		t.Fatalf("recovery alerts = %v", got)
	}
}
