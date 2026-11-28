//go:build windows

package proc

import (
	"fmt"
	"os/exec"
	"syscall"
)

// findPortPIDs lists the processes listening on a TCP port.
func findPortPIDs(port int) ([]int, error) {
	cmd := exec.Command("netstat", "-ano", "-p", "tcp")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("无法读取端口占用: %w", err)
	}
	return parseNetstat(string(out), port), nil
}
