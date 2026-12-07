//go:build !unix

package taskrunner

import (
	"os/exec"
	"time"
)

// configureTaskProcess bounds the wait for held output pipes after cancel.
// shortcut: non-Unix platforms kill only task itself (not the processes it started), add a Windows job object when ateam task runs there.
func configureTaskProcess(cmd *exec.Cmd) {
	cmd.WaitDelay = time.Second
}
