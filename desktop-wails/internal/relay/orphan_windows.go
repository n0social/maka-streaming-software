//go:build windows

package relay

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/n0social/maka-streaming-software/desktop-wails/internal/winproc"
)

// OrphanRelayReport mirrors Electron detectOrphanRelayProcesses (relay.ts).
type OrphanRelayReport struct {
	OrphanCount     int
	TotalCount      int
	OrphanPids      []int
	PortListenerPid int
	PortConflict    bool
}

// OwnedPIDFromSnapshot returns the manager-owned relay PID from a snapshot (0 if unknown).
func OwnedPIDFromSnapshot(snap Snapshot) int {
	switch v := snap.Pid.(type) {
	case int:
		return v
	case int64:
		return int(v)
	case float64:
		return int(v)
	default:
		return 0
	}
}

// DetectOrphanRelayProcesses finds legacy relay executables and port 38473 conflicts.
func DetectOrphanRelayProcesses(ownedPid int) OrphanRelayReport {
	report := OrphanRelayReport{}
	var pids []int
	for _, image := range legacyRelayExeNames {
		pids = append(pids, tasklistPids(image)...)
	}
	report.TotalCount = len(pids)
	if ownedPid > 0 {
		for _, pid := range pids {
			if pid != ownedPid {
				report.OrphanPids = append(report.OrphanPids, pid)
			}
		}
	} else {
		report.OrphanPids = append(report.OrphanPids, pids...)
	}
	report.OrphanCount = len(report.OrphanPids)

	portPid := listenerPIDOnPort(DefaultPort)
	if portPid > 0 {
		report.PortListenerPid = portPid
		if ownedPid > 0 && portPid != ownedPid {
			report.PortConflict = true
		}
	}
	return report
}

func tasklistPids(image string) []int {
	out, err := winproc.Command("tasklist", "/FI", "IMAGENAME eq "+image, "/FO", "CSV", "/NH").
		CombinedOutput()
	if err != nil {
		return nil
	}
	escaped := strings.ReplaceAll(image, ".", `\.`)
	re := regexp.MustCompile(`(?i)"` + escaped + `","(\d+)"`)
	var pids []int
	for _, line := range strings.Split(string(out), "\r\n") {
		m := re.FindStringSubmatch(line)
		if len(m) < 2 {
			continue
		}
		pid, err := strconv.Atoi(m[1])
		if err == nil && pid > 0 {
			pids = append(pids, pid)
		}
	}
	return pids
}

func listenerPIDOnPort(port int) int {
	script := `$c = Get-NetTCPConnection -LocalPort ` + itoa(port) +
		` -State Listen -ErrorAction SilentlyContinue | Select-Object -First 1; if ($c) { $c.OwningProcess }`
	out, err := winproc.Command("powershell.exe", "-NoProfile", "-Command", script).CombinedOutput()
	if err != nil {
		return 0
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(out)))
	if err != nil || pid <= 0 {
		return 0
	}
	return pid
}