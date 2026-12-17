//go:build unix

package tunnel

import (
	"os/exec"
	"syscall"
	"time"
)

// setupProc puts ssh in its own process group and, when the context ends,
// terminates the whole group, so no ssh (or ProxyCommand helper) is left
// behind holding the remote port after Agentchi quits.
func setupProc(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		if cmd.Process == nil {
			return nil
		}
		return syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM)
	}
	cmd.WaitDelay = 3 * time.Second // then SIGKILL
}
