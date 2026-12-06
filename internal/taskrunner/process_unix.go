//go:build unix

package taskrunner

import (
	"os/exec"
	"syscall"
	"time"
)

// configureTaskProcess puts task in its own process group and kills that group on cancel, so a child task started
// (a test binary, sleep) neither outlives the deadline nor holds the output pipe open past it (#469).
func configureTaskProcess(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = time.Second
}
