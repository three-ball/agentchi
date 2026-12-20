package tunnel

import (
	"bytes"
	"context"
	"fmt"
	"github.com/three-ball/agentchi/internal/proc"
	"os/exec"
	"strings"
	"time"
)

// IsForwardFailure reports whether ssh stopped because the remote port is
// already taken (typically by a stale sshd from an earlier tunnel).
func IsForwardFailure(msg string) bool {
	return strings.Contains(msg, "remote port forwarding failed")
}

// clearScript runs on the remote machine with the port as $1. It stops a
// listener on 127.0.0.1:$1 only when that listener is an sshd session; any
// other program is left alone and reported.
const clearScript = `port=$1
case "$port" in ''|*[!0-9]*) echo "bad port" >&2; exit 2;; esac
pids=$( (ss -H -ltnp "sport = :$port" 2>/dev/null || true) | grep -o 'pid=[0-9]*' | cut -d= -f2 | sort -u)
if [ -z "$pids" ] && command -v fuser >/dev/null 2>&1; then
  pids=$(fuser -n tcp "$port" 2>/dev/null | tr -s ' ' '\n' | grep -E '^[0-9]+$')
fi
if [ -z "$pids" ]; then echo "nothing listens on $port (or its owner is not visible to this user)"; exit 0; fi
for pid in $pids; do
  comm=$(cat /proc/$pid/comm 2>/dev/null)
  case "$comm" in
    sshd|sshd-session|sshd-auth) kill "$pid" && echo "stopped stale $comm $pid on port $port";;
    *) echo "port $port is held by '$comm' ($pid), not stopping it" >&2;;
  esac
done
`

// ClearStale connects to host and stops a stale sshd holding port. It returns
// what the remote script printed.
func ClearStale(ctx context.Context, sshBin, host string, port int) (string, error) {
	if sshBin == "" {
		sshBin = "ssh"
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, sshBin, "-T", "-o", "BatchMode=yes", "-o", "ConnectTimeout=15",
		host, "sh", "-s", "--", fmt.Sprint(port))
	setupProc(cmd)
	cmd.Stdin = strings.NewReader(clearScript)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	msg := strings.TrimSpace(out.String() + " " + errb.String())
	if err != nil {
		return msg, fmt.Errorf("%w: %s", err, msg)
	}
	return msg, nil
}

// Identity returns "user@hostname:port" as ssh resolves host (ssh -G), so two
// spellings of the same server (an alias, "root@1.2.3.4", "1.2.3.4") compare equal.
func Identity(sshBin, host string) (string, error) {
	if sshBin == "" {
		sshBin = "ssh"
	}
	cmd := exec.Command(sshBin, "-G", host)
	proc.NoWindow(cmd)
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	var user, name, port string
	for _, l := range strings.Split(string(out), "\n") {
		f := strings.Fields(l)
		if len(f) < 2 {
			continue
		}
		switch f[0] {
		case "user":
			user = f[1]
		case "hostname":
			name = strings.ToLower(f[1])
		case "port":
			port = f[1]
		}
	}
	if name == "" {
		return "", fmt.Errorf("ssh -G %s: no hostname in output", host)
	}
	return fmt.Sprintf("%s@%s:%s", user, name, port), nil
}
