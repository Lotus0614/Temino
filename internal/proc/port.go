package proc

import (
	"sort"
	"strconv"
	"strings"
)

// parseNetstat finds the PIDs listening on port in the output of
// `netstat -ano -p tcp`.
func parseNetstat(text string, port int) []int {
	suffix := ":" + strconv.Itoa(port)
	seen := map[int]bool{}
	var pids []int
	for _, line := range strings.Split(text, "\n") {
		if !strings.Contains(line, "LISTENING") && !strings.Contains(line, "LISTEN") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 4 {
			continue
		}
		if !strings.HasSuffix(fields[1], suffix) {
			continue
		}
		pid, err := strconv.Atoi(fields[len(fields)-1])
		if err != nil || pid <= 0 || seen[pid] {
			continue
		}
		seen[pid] = true
		pids = append(pids, pid)
	}
	sort.Ints(pids)
	return pids
}

// parsePIDList reads the whitespace separated PIDs printed by lsof -t or
// fuser.
func parsePIDList(text string) []int {
	seen := map[int]bool{}
	var pids []int
	for _, field := range strings.Fields(text) {
		pid, err := strconv.Atoi(field)
		if err != nil || pid <= 0 || seen[pid] {
			continue
		}
		seen[pid] = true
		pids = append(pids, pid)
	}
	sort.Ints(pids)
	return pids
}
