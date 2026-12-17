// Package tunnel keeps SSH reverse tunnels alive so hooks on a remote machine
// can reach Agentchi on 127.0.0.1 there. It runs the system `ssh` client, so
// ~/.ssh/config, ssh-agent, keys and ProxyJump all work as usual.
package tunnel

import (
	"context"
	"fmt"
	"os/exec"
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

// Status is the last known state of one tunnel.
type Status struct {
	Host    string
	Up      bool
	LastErr string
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

	mu     sync.Mutex
	status map[string]*Status
}

func (m *Manager) logf(f string, a ...any) {
	if m.Logf != nil {
		m.Logf(f, a...)
	}
}

func (m *Manager) set(host string, up bool, err string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.status == nil {
		m.status = map[string]*Status{}
	}
	m.status[host] = &Status{Host: host, Up: up, LastErr: err}
}

// Statuses returns a copy of every tunnel's state.
func (m *Manager) Statuses() []Status {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]Status, 0, len(m.status))
	for _, s := range m.status {
		out = append(out, *s)
	}
	return out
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
		var stderr tail
		cmd.Stderr = &stderr
		m.set(host, false, "connecting")
		if err := cmd.Start(); err != nil {
			m.set(host, false, err.Error())
			m.logf("tunnel %s: cannot start ssh: %v", host, err)
		} else {
			// ssh -N prints nothing on success, so treat "still running after a moment" as up.
			up := time.AfterFunc(3*time.Second, func() { m.set(host, true, "") })
			err = cmd.Wait()
			up.Stop()
			if ctx.Err() != nil {
				m.set(host, false, "stopped")
				return
			}
			msg := stderr.String()
			if msg == "" && err != nil {
				msg = err.Error()
			}
			m.set(host, false, msg)
			m.logf("tunnel %s: ssh exited: %s", host, msg)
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
