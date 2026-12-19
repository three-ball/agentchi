package install

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
)

//go:embed remote.py
var remoteScript string

// RemoteScript returns the python3 program that installs hooks on a remote machine.
func RemoteScript() string { return remoteScript }

// RemoteResult is what the remote script reports.
type RemoteResult struct {
	Path       string   `json:"path"`
	Events     []string `json:"events"`
	Statusline bool     `json:"statusline"` // install: the status line was set up; uninstall: it was removed; status: it is set up
}

// remoteArgs builds the ssh command line. The script is sent on stdin, so
// nothing has to be copied to the remote machine first.
func remoteArgs(host, action, addr, path, agent string, statusline bool) []string {
	args := []string{
		"-T", "-o", "BatchMode=yes", "-o", "ConnectTimeout=15", host,
		"python3", "-", action, shQuote(addr), shQuote(path), shQuote(agent),
	}
	if statusline {
		args = append(args, shQuote("statusline"))
	}
	return args
}

// shQuote quotes for the remote shell, keeping a leading ~/ expandable by python.
func shQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

// Remote runs action (install, uninstall or status) on host over ssh.
// addr is the loopback address, on the remote machine, hooks should post to.
func Remote(sshBin, host, action, addr, path, agent string, statusline bool) (*RemoteResult, error) {
	if sshBin == "" {
		sshBin = "ssh"
	}
	if agent == "" {
		agent = "claude"
	}
	if path == "" {
		path = "~/.claude/settings.json"
		if agent == "codex" {
			path = "~/.codex/hooks.json"
		}
	}
	cmd := exec.Command(sshBin, remoteArgs(host, action, addr, path, agent, statusline)...)
	cmd.Stdin = strings.NewReader(remoteScript)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(errb.String())
		if msg == "" {
			msg = err.Error()
		}
		return nil, fmt.Errorf("%s: %s", host, msg)
	}
	var r RemoteResult
	if err := json.Unmarshal(bytes.TrimSpace(out.Bytes()), &r); err != nil {
		return nil, fmt.Errorf("%s: unexpected reply %q", host, out.String())
	}
	return &r, nil
}
