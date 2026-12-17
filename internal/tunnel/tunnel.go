// Package tunnel keeps SSH reverse tunnels alive so hooks on a remote machine
// can reach Agentchi on 127.0.0.1 there. It runs the system `ssh` client, so
// ~/.ssh/config, ssh-agent, keys and ProxyJump all work as usual.
package tunnel

import (
	"context"
	"fmt"
	"os/exec"
	"sort"
	"strings"
	"sync"
	"time"
)

// Args returns the ssh arguments for a reverse tunnel: the remote machine's
// 127.0.0.1:remotePort is forwarded to localAddr on this machine.
func Args(host string, remotePort int, localAddr string) []string {
	return []string{
		"-N", "-T",
		"-o", "BatchMode=yes", // never wait for a password prompt we cannot answer
		"-o", "ExitOnForwardFailure=yes",
		"-o", "ServerAliveInterval=15",
		"-o", "ServerAliveCountMax=3",
		"-o", "ConnectTimeout=15",
		"-R", fmt.Sprintf("127.0.0.1:%d:%s", remotePort, localAddr),
		host,
	}
}

// Tunnel states.
const (
	Connecting = "connecting"
	Up         = "up"
	Down       = "down"
)

// Status is the last known state of one tunnel.
type Status struct {
	Host       string    `json:"host"`
	State      string    `json:"state"`
	LastErr    string    `json:"lastErr,omitempty"`
	Reconnects int       `json:"reconnects"` // times a working tunnel dropped
	Since      time.Time `json:"since"`
	// Alerted is true while a drop has lasted longer than DownGrace, so the UI
	// only shouts about real outages, not a reconnect that takes a second.
	Alerted bool `json:"alerted"`
}

// Manager runs one supervised tunnel per host.
type Manager struct {
	SSH       string // path of the ssh binary, "ssh" by default
	LocalAddr string
	Logf      func(format string, args ...any)

	// MinUp is how long a connection must last before backoff resets.
	MinUp time.Duration
	// Backoff bounds, defaults 2s and 60s.
	BackoffMin, BackoffMax time.Duration
	// DownGrace is how long a tunnel may stay down before OnAlert(host, false, err)
	// fires, default 10s. When it comes back after such an alert,
	// OnAlert(host, true, "") fires once.
	DownGrace time.Duration
	OnAlert   func(host string, up bool, lastErr string)

	mu     sync.Mutex
	status map[string]*Status
	timers map[string]*time.Timer
	wg     sync.WaitGroup
}

// Start runs Run in the background; Wait blocks until every started tunnel
// has stopped (its ssh process killed). Cancel the context, then Wait, before
// the program exits, or ssh is left behind.
func (m *Manager) Start(ctx context.Context, host string, remotePort int) {
	m.wg.Add(1)
	go func() {
		defer m.wg.Done()
		m.Run(ctx, host, remotePort)
	}()
}

// Wait blocks until all tunnels started with Start have stopped.
func (m *Manager) Wait() { m.wg.Wait() }

func (m *Manager) logf(f string, a ...any) {
	if m.Logf != nil {
		m.Logf(f, a...)
	}
}

// set records a state change and drives the debounced alerts.
func (m *Manager) set(host, state, err string) {
	m.mu.Lock()
	if m.status == nil {
		m.status = map[string]*Status{}
		m.timers = map[string]*time.Timer{}
	}
	s := m.status[host]
	if s == nil {
		s = &Status{Host: host, Since: time.Now()}
		m.status[host] = s
	}
	wasUp := s.State == Up
	if s.State != state {
		s.Since = time.Now()
	}
	s.State, s.LastErr = state, err
	var fire func()
	switch {
	case state == Up:
		if t := m.timers[host]; t != nil {
			t.Stop()
			delete(m.timers, host)
		}
		if s.Alerted {
			s.Alerted = false
			fire = func() { m.alert(host, true, "") }
		}
	case m.timers[host] == nil && !s.Alerted: // first non-up moment of an outage
		if wasUp {
			s.Reconnects++
		}
		grace := m.DownGrace
		if grace == 0 {
			grace = 10 * time.Second
		}
		m.timers[host] = time.AfterFunc(grace, func() { m.graceOver(host) })
	}
	m.mu.Unlock()
	if fire != nil {
		fire()
	}
}

func (m *Manager) graceOver(host string) {
	m.mu.Lock()
	s := m.status[host]
	delete(m.timers, host)
	if s == nil || s.State == Up || s.Alerted {
		m.mu.Unlock()
		return
	}
	s.Alerted = true
	msg := s.LastErr
	m.mu.Unlock()
	m.alert(host, false, msg)
}

func (m *Manager) alert(host string, up bool, msg string) {
	if m.OnAlert != nil {
		m.OnAlert(host, up, msg)
	}
}

// Statuses returns a copy of every tunnel's state, sorted by host.
func (m *Manager) Statuses() []Status {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]Status, 0, len(m.status))
	for _, s := range m.status {
		out = append(out, *s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Host < out[j].Host })
	return out
}

func (m *Manager) lastErr(host string) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	if s := m.status[host]; s != nil {
		return s.LastErr
	}
	return ""
}

// Run keeps a tunnel to host open until ctx is cancelled, reconnecting with
// exponential backoff. It blocks.
func (m *Manager) Run(ctx context.Context, host string, remotePort int) {
	sshBin := m.SSH
	if sshBin == "" {
		sshBin = "ssh"
	}
	minB, maxB, minUp := m.BackoffMin, m.BackoffMax, m.MinUp
	if minB == 0 {
		minB = 2 * time.Second
	}
	if maxB == 0 {
		maxB = 60 * time.Second
	}
	if minUp == 0 {
		minUp = 30 * time.Second
	}
	backoff := minB
	for ctx.Err() == nil {
		start := time.Now()
		cmd := exec.CommandContext(ctx, sshBin, Args(host, remotePort, m.LocalAddr)...)
		setupProc(cmd)
		var stderr tail
		cmd.Stderr = &stderr
		m.set(host, Connecting, m.lastErr(host))
		if err := cmd.Start(); err != nil {
			m.set(host, Down, err.Error())
			m.logf("tunnel %s: cannot start ssh: %v", host, err)
		} else {
			// ssh -N prints nothing on success, so treat "still running after a moment" as up.
			up := time.AfterFunc(3*time.Second, func() { m.set(host, Up, "") })
			err = cmd.Wait()
			up.Stop()
			if ctx.Err() != nil {
				m.set(host, Down, "stopped")
				return
			}
			msg := stderr.String()
			if msg == "" && err != nil {
				msg = err.Error()
			}
			m.set(host, Down, msg)
			m.logf("tunnel %s: ssh exited: %s", host, msg)
			if IsForwardFailure(msg) {
				// The port is held, usually by an sshd whose client is gone.
				out, cerr := ClearStale(ctx, sshBin, host, remotePort)
				m.logf("tunnel %s: clearing stale listener: %s (err: %v)", host, out, cerr)
				if cerr == nil && strings.Contains(out, "stopped stale") {
					backoff = minB
					select {
					case <-ctx.Done():
						return
					case <-time.After(minB):
					}
					continue
				}
			}
		}
		if time.Since(start) >= minUp {
			backoff = minB
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(backoff):
		}
		if backoff *= 2; backoff > maxB {
			backoff = maxB
		}
	}
}

// tail keeps the last 300 bytes written to it.
type tail struct {
	mu sync.Mutex
	b  []byte
}

func (t *tail) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.b = append(t.b, p...)
	if len(t.b) > 300 {
		t.b = t.b[len(t.b)-300:]
	}
	return len(p), nil
}

func (t *tail) String() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return string(trimSpace(t.b))
}

func trimSpace(b []byte) []byte {
	for len(b) > 0 && (b[len(b)-1] == '\n' || b[len(b)-1] == ' ' || b[len(b)-1] == '\r') {
		b = b[:len(b)-1]
	}
	return b
}
