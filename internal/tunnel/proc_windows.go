//go:build windows

package tunnel

import (
	"os/exec"
	"time"

	"github.com/three-ball/agentchi/internal/proc"
)

// setupProc hides the console and lets Go kill ssh.exe when the context ends. ssh.exe starts no helper of its own
// unless ProxyCommand is used, so there is no process group to clean up as on Unix.
func setupProc(cmd *exec.Cmd) {
	proc.NoWindow(cmd)
	cmd.WaitDelay = 3 * time.Second
}
