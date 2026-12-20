//go:build !unix && !windows

package tunnel

import (
	"os/exec"
	"time"
)

func setupProc(cmd *exec.Cmd) { cmd.WaitDelay = 3 * time.Second }
