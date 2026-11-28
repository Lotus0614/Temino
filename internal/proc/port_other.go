//go:build !windows

package proc

import (
	"fmt"
	"os/exec"
	"strconv"
)

// findPortPIDs lists the processes listening on a TCP port, with lsof where
// it exists and fuser otherwise.
func findPortPIDs(port int) ([]int, error) {
	if out, err := exec.Command("lsof", "-nP", "-iTCP:"+strconv.Itoa(port), "-sTCP:LISTEN", "-t").Output(); err == nil {
		return parsePIDList(string(out)), nil
	}
	if out, err := exec.Command("fuser", "-n", "tcp", strconv.Itoa(port)).Output(); err == nil {
		return parsePIDList(string(out)), nil
	}
	return nil, fmt.Errorf("无法读取端口占用：需要 lsof 或 fuser")
}
