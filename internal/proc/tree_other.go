//go:build !windows

package proc

import (
	"errors"
	"os/exec"
	"syscall"
	"time"
)

// processTree is a process group on macOS and Linux: the app is started as a
// group leader, so a signal reaches everything it spawned.
type processTree struct{ pid int }

func attachTree(pid int) (*processTree, error) {
	return &processTree{pid: pid}, nil
}

func (t *processTree) terminate(grace time.Duration) error {
	_ = syscall.Kill(-t.pid, syscall.SIGTERM)
	time.Sleep(grace)
	err := syscall.Kill(-t.pid, syscall.SIGKILL)
	if errors.Is(err, syscall.ESRCH) {
		return nil
	}
	return err
}

func (t *processTree) close() {}

func configureCommand(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

// killProcessTree force-kills a process, for Kill Port.
func killProcessTree(pid int) error {
	err := syscall.Kill(pid, syscall.SIGKILL)
	if errors.Is(err, syscall.ESRCH) {
		return nil
	}
	return err
}
