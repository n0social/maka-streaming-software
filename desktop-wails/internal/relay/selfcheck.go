package relay

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// VerifyCheck is one row in diagnostics:verify / relay self-check (Electron-shaped).
type VerifyCheck struct {
	Name   string `json:"name"`
	Ok     bool   `json:"ok"`
	Detail string `json:"detail"`
}

// HealthProbe captures a structured /health result (not just HTTP status).
type HealthProbe struct {
	OK       bool
	HTTPCode int
	Detail   string
	Version  string
	HasToken bool
}

// ProbeRelayHealth GETs /health on the configured relay base URL and validates JSON shape.
func ProbeRelayHealth(ctx context.Context, client *http.Client, baseURL string) HealthProbe {
	if client == nil {
		client = &http.Client{Timeout: requestTimeout}
	}
	url := strings.TrimRight(baseURL, "/") + HealthPath
	if ctx == nil {
		ctx = context.Background()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return HealthProbe{Detail: err.Error()}
	}
	req.Header.Set("Accept", "application/json")
	res, err := client.Do(req)
	if err != nil {
		return HealthProbe{Detail: err.Error()}
	}
	defer res.Body.Close()
	probe := HealthProbe{HTTPCode: res.StatusCode}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		probe.Detail = fmt.Sprintf("HTTP %d from %s", res.StatusCode, url)
		return probe
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, 256*1024))
	if err != nil {
		probe.Detail = err.Error()
		return probe
	}
	var payload map[string]any
	if err := json.Unmarshal(body, &payload); err != nil {
		probe.Detail = "invalid JSON: " + err.Error()
		return probe
	}
	if v, _ := payload["version"].(string); v != "" {
		probe.Version = v
	}
	if tok, _ := payload["relayToken"].(string); strings.TrimSpace(tok) != "" {
		probe.HasToken = true
	}
	if !probe.HasToken {
		probe.Detail = "HTTP 200 but relayToken missing"
		return probe
	}
	probe.OK = true
	if probe.Version != "" {
		probe.Detail = fmt.Sprintf("HTTP %d relayToken OK (v%s)", res.StatusCode, probe.Version)
	} else {
		probe.Detail = fmt.Sprintf("HTTP %d relayToken OK", res.StatusCode)
	}
	return probe
}

// CheckRestartCounter reports whether auto-restart budget is still available for recovery.
func CheckRestartCounter(restarts int) (ok bool, detail string) {
	if restarts < 0 {
		restarts = 0
	}
	if restarts >= maxAutoRestarts {
		return false, fmt.Sprintf("%d/%d — recovery budget exhausted; quit and reopen Maka", restarts, maxAutoRestarts)
	}
	if restarts > 0 {
		return true, fmt.Sprintf("%d/%d recovery restarts", restarts, maxAutoRestarts)
	}
	return true, fmt.Sprintf("0/%d restarts", maxAutoRestarts)
}

// CheckRelayListenPort summarizes localhost:38473 ownership from orphan detection + lifecycle.
func CheckRelayListenPort(lifecycle string, ownedPid int, orphan OrphanRelayReport) (ok bool, detail string) {
	addr := fmt.Sprintf("127.0.0.1:%d", DefaultPort)
	if orphan.PortConflict {
		return false, fmt.Sprintf("%s held by PID %d (manager owns %d)", addr, orphan.PortListenerPid, ownedPid)
	}
	if orphan.PortListenerPid > 0 {
		if ownedPid > 0 && orphan.PortListenerPid == ownedPid {
			return true, fmt.Sprintf("%s listener PID %d", addr, ownedPid)
		}
		if ownedPid == 0 {
			return false, fmt.Sprintf("%s already listening (PID %d) before relay start", addr, orphan.PortListenerPid)
		}
	}
	switch lifecycle {
	case "ready", "live", "starting":
		if ownedPid > 0 {
			return true, fmt.Sprintf("%s expected for relay PID %d", addr, ownedPid)
		}
		return true, addr + " (relay process starting)"
	case "stopped", "error":
		if orphan.PortListenerPid > 0 {
			return false, fmt.Sprintf("%s still in use by PID %d while lifecycle %q", addr, orphan.PortListenerPid, lifecycle)
		}
		return true, addr + " free"
	default:
		return true, addr
	}
}

// SelfCheckInput feeds BuildRelaySelfChecks (manager snapshot + install layout).
type SelfCheckInput struct {
	EntryPath    string
	NodeOK       bool
	NodeDetail   string
	Snapshot     Snapshot
	OwnedPID     int
	Orphan       OrphanRelayReport
	Health       HealthProbe
	StudioOpen   bool
	StudioDetail string
}

// BuildRelaySelfChecks assembles verify rows shared by App.VerifySystem and unit tests.
func BuildRelaySelfChecks(in SelfCheckInput) []VerifyCheck {
	checks := []VerifyCheck{}

	entryOk := in.EntryPath != ""
	checks = append(checks, VerifyCheck{
		Name:   "relay-entry",
		Ok:     entryOk,
		Detail: in.EntryPath,
	})

	nodeDetail := in.NodeDetail
	if nodeDetail == "" && !in.NodeOK {
		nodeDetail = "node\\node.exe not found beside MakaLight.exe"
	}
	checks = append(checks, VerifyCheck{
		Name:   "relay-node",
		Ok:     in.NodeOK,
		Detail: nodeDetail,
	})
	checks = append(checks, VerifyCheck{
		Name:   "relay-binary",
		Ok:     entryOk,
		Detail: in.EntryPath,
	})

	lc := in.Snapshot.Lifecycle
	lifecycleOk := lc == "ready" || lc == "running" || lc == "live"
	lifecycleDetail := lc
	if in.Snapshot.Error != nil && fmt.Sprint(in.Snapshot.Error) != "" {
		lifecycleDetail += " — " + fmt.Sprint(in.Snapshot.Error)
	}
	checks = append(checks, VerifyCheck{
		Name:   "relay-lifecycle",
		Ok:     lifecycleOk,
		Detail: lifecycleDetail,
	})

	healthOk := in.Health.OK
	healthDetail := in.Health.Detail
	if healthDetail == "" {
		healthDetail = "not probed"
	}
	checks = append(checks, VerifyCheck{
		Name:   "relay-health",
		Ok:     healthOk,
		Detail: healthDetail,
	})

	portOk, portDetail := CheckRelayListenPort(lc, in.OwnedPID, in.Orphan)
	checks = append(checks, VerifyCheck{
		Name:   "relay-port",
		Ok:     portOk,
		Detail: portDetail,
	})

	restartOk, restartDetail := CheckRestartCounter(in.Snapshot.Restarts)
	checks = append(checks, VerifyCheck{
		Name:   "relay-restarts",
		Ok:     restartOk,
		Detail: restartDetail,
	})

	orphanOk := in.Orphan.OrphanCount == 0 && !in.Orphan.PortConflict
	orphanDetail := formatOrphanDetail(in.Orphan, orphanOk)
	checks = append(checks, VerifyCheck{
		Name:   "relay-orphans",
		Ok:     orphanOk,
		Detail: orphanDetail,
	})

	studioDetail := in.StudioDetail
	if studioDetail == "" {
		studioDetail = "open"
	}
	checks = append(checks, VerifyCheck{
		Name:   "studio-window",
		Ok:     in.StudioOpen,
		Detail: studioDetail,
	})

	return checks
}

func formatOrphanDetail(orphan OrphanRelayReport, orphanOk bool) string {
	if orphanOk {
		if orphan.TotalCount > 0 {
			return fmt.Sprintf("%d relay process(es), none orphaned", orphan.TotalCount)
		}
		return "no stray relay executable"
	}
	parts := []string{}
	if orphan.OrphanCount > 0 {
		pidStrs := make([]string, len(orphan.OrphanPids))
		for i, p := range orphan.OrphanPids {
			pidStrs[i] = fmt.Sprintf("%d", p)
		}
		parts = append(parts, fmt.Sprintf("%d orphan PID(s): %s", orphan.OrphanCount, strings.Join(pidStrs, ", ")))
	}
	if orphan.PortConflict {
		parts = append(parts, fmt.Sprintf("port %d held by PID %d", DefaultPort, orphan.PortListenerPid))
	}
	return strings.Join(parts, "; ")
}

// RunSelfCheck probes /health and builds checks for the current manager state.
func (m *Manager) RunSelfCheck(ctx context.Context) []VerifyCheck {
	if m == nil {
		return nil
	}
	if ctx == nil {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
	}
	snap := m.GetSnapshot()
	ownedPid := OwnedPIDFromSnapshot(snap)
	orphan := DetectOrphanRelayProcesses(ownedPid)
	health := ProbeRelayHealth(ctx, m.client, BaseURL)
	launch := m.LaunchContext()
	nodeOK := launch["nodeBin"] != ""
	nodeDetail := launch["nodeBin"]
	if !nodeOK {
		nodeDetail = launch["nodeError"]
	}
	return BuildRelaySelfChecks(SelfCheckInput{
		EntryPath:  m.EntryPath(),
		NodeOK:     nodeOK,
		NodeDetail: nodeDetail,
		Snapshot:   snap,
		OwnedPID:   ownedPid,
		Orphan:     orphan,
		Health:     health,
		StudioOpen: true,
	})
}

// VerifyChecksOK returns true when every check passed.
func VerifyChecksOK(checks []VerifyCheck) bool {
	for _, c := range checks {
		if !c.Ok {
			return false
		}
	}
	return true
}
