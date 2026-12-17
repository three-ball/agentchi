package main

import (
	"fmt"
	"sync"
	"time"

	"github.com/three-ball/agentchi/internal/config"
	"github.com/three-ball/agentchi/internal/install"
	"github.com/three-ball/agentchi/internal/server"
)

// hookWatch finds out which Agentchi hooks are missing, here (read on every call, it is one small file) and on the
// SSH hosts (asked read-only over ssh now and then), so the dock can tell the user to run `agentchi hooks install`.
type hookWatch struct {
	mu     sync.Mutex
	remote map[string][]string // host -> missing events, from the last successful check
	order  []string
}

func (w *hookWatch) gaps() []server.HookGap {
	var out []server.HookGap
	if path, err := install.DefaultSettingsPath(); err == nil {
		if on, err := install.Status(path); err == nil {
			if m := install.Missing(on); len(m) > 0 {
				out = append(out, server.HookGap{Host: "local", Missing: m})
			}
		}
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	for _, h := range w.order {
		if m := w.remote[h]; len(m) > 0 {
			out = append(out, server.HookGap{Host: h, Missing: m})
		}
	}
	return out
}

// run checks every host in hosts.json, first after a short delay and then every 10 minutes.
// shortcut: host list is read once at start; a host added later is checked after the next restart.
func (w *hookWatch) run(stop <-chan struct{}) {
	hosts, err := config.LoadHosts(config.HostsPath())
	if err != nil || len(hosts) == 0 {
		return
	}
	for i, d := 0, 15*time.Second; ; i, d = i+1, 10*time.Minute {
		select {
		case <-stop:
			return
		case <-time.After(d):
		}
		for _, h := range hosts {
			r, err := install.Remote("", h.SSH, "status", fmt.Sprintf("127.0.0.1:%d", h.Port(defaultPort)), "")
			if err != nil {
				continue // unreachable now: keep what we knew
			}
			w.mu.Lock()
			if w.remote == nil {
				w.remote = map[string][]string{}
			}
			if _, seen := w.remote[h.SSH]; !seen {
				w.order = append(w.order, h.SSH)
			}
			w.remote[h.SSH] = install.Missing(r.Events)
			w.mu.Unlock()
		}
	}
}
