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

func writeFake(t *testing.T, dir, body string) string {
	t.Helper()
	p := filepath.Join(dir, "ssh")
	if err := os.WriteFile(p, []byte("#!/bin/sh\n"+body), 0o755); err != nil {
		t.Fatal(err)
	}
	return p
}

// First tunnel attempt fails with a taken port; Run must call the clear step
// (ssh ... sh -s) and then retry the tunnel.
func TestRunClearsStaleListener(t *testing.T) {
	dir := t.TempDir()
	log := filepath.Join(dir, "calls")
	fake := writeFake(t, dir, `
case "$*" in
  *"sh -s"*) cat >/dev/null; echo clear >> `+log+`; echo "stopped stale sshd 123 on port 47821"; exit 0;;
esac
if [ ! -f `+dir+`/failed ]; then
  touch `+dir+`/failed; echo tunnel >> `+log+`
  echo "Error: remote port forwarding failed for listen port 47821" >&2; exit 255
fi
echo tunnel >> `+log+`; exec sleep 30
`)
	m := &Manager{SSH: fake, LocalAddr: "127.0.0.1:1", BackoffMin: 20 * time.Millisecond, BackoffMax: 40 * time.Millisecond}
	ctx, cancel := context.WithTimeout(context.Background(), 1500*time.Millisecond)
	defer cancel()
	m.Start(ctx, "box", 47821)
	time.Sleep(700 * time.Millisecond)
	cancel()
	m.Wait()
	b, _ := os.ReadFile(log)
	if got := strings.Fields(string(b)); strings.Join(got, ",") != "tunnel,clear,tunnel" {
		t.Fatalf("call order = %v, want tunnel,clear,tunnel", got)
	}
}

// Cancelling must kill ssh and its children (the whole process group).
func TestCancelKillsProcessGroup(t *testing.T) {
	dir := t.TempDir()
	pidfile := filepath.Join(dir, "child.pid")
	fake := writeFake(t, dir, "sleep 60 &\necho $! > "+pidfile+"\nwait\n")
	m := &Manager{SSH: fake, LocalAddr: "127.0.0.1:1"}
	ctx, cancel := context.WithCancel(context.Background())
	m.Start(ctx, "box", 47821)
	var pid int
	for i := 0; i < 100 && pid == 0; i++ {
		time.Sleep(20 * time.Millisecond)
		b, _ := os.ReadFile(pidfile)
		fmt.Sscan(string(b), &pid)
	}
	if pid == 0 {
		t.Fatal("fake ssh never started")
	}
	cancel()
	m.Wait()
	time.Sleep(100 * time.Millisecond)
	// A killed orphan may linger as a zombie when pid 1 does not reap it.
	if st, _ := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid)); len(st) > 0 && !strings.Contains(string(st), ") Z ") {
		t.Fatalf("child process %d still alive after cancel", pid)
	}
}

func TestIdentity(t *testing.T) {
	dir := t.TempDir()
	fake := writeFake(t, dir, `
case "$2" in
  root@10.0.0.4|10.0.0.4|alias) printf 'user root\nhostname 10.0.0.4\nport 22\n';;
  *) printf 'user bob\nhostname other\nport 22\n';;
esac
`)
	a, _ := Identity(fake, "10.0.0.4")
	b, _ := Identity(fake, "root@10.0.0.4")
	c, _ := Identity(fake, "x")
	if a == "" || a != b || a == c {
		t.Fatalf("identities %q %q %q", a, b, c)
	}
}

func TestIsForwardFailure(t *testing.T) {
	if !IsForwardFailure("Error: remote port forwarding failed for listen port 47821") || IsForwardFailure("Connection refused") {
		t.Fatal("wrong classification")
	}
}
