//go:build !windows

package relay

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

// DetectOrphanRelayProcesses is a no-op off Windows (Electron reports empty).
func DetectOrphanRelayProcesses(_ int) OrphanRelayReport {
	return OrphanRelayReport{}
}