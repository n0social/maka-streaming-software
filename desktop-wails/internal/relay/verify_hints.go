package relay

import "strings"

func VerifyHint(name string, ok bool, detail string) string {
	if ok {
		return ""
	}
	d := strings.ToLower(detail)
	switch name {
	case "relay-entry", "relay-binary":
		return "Reinstall MakaLight-amd64-installer.exe so the relay folder sits beside MakaLight.exe, or use Settings → Reveal relay folder to confirm layout."
	case "relay-node":
		return "Reinstall MakaLight — the portable Node runtime (node\\node.exe) must be next to MakaLight.exe."
	case "relay-lifecycle":
		if strings.Contains(d, "not found") {
			return VerifyHint("relay-entry", false, detail)
		}
		if strings.Contains(d, "node") {
			return VerifyHint("relay-node", false, detail)
		}
		return "Wait ~20s for the relay chip to show Ready, or press Start relay. If it stays stuck, run Verify in Diagnostics and quit/reopen Maka."
	case "relay-health":
		if strings.Contains(d, "relaytoken missing") {
			return "Relay responded but did not return relayToken — quit Maka, end any stray node.exe relay children, then reopen."
		}
		if strings.Contains(d, "econnrefused") || strings.Contains(d, "connection refused") {
			return "Nothing is listening on 127.0.0.1:38473 — wait for Ready or press Start relay."
		}
		return "Confirm GET http://127.0.0.1:38473/health returns JSON with relayToken (firewall should allow localhost)."
	case "relay-port":
		if strings.Contains(d, "held by") || strings.Contains(d, "already listening") {
			return "Port 38473 is in use — quit other Maka/Electron installs, end orphan relay PIDs in Task Manager, then reopen MakaLight."
		}
		return "Free port 38473 (close old Maka) and start relay again."
	case "relay-restarts":
		return "Auto-recovery used all 30 restarts — fully quit MakaLight (not just minimize) and reopen before going live."
	case "relay-orphans":
		return "End stray MAKArelay / TabcastRelay / node relay children in Task Manager, then reopen MakaLight."
	case "studio-window":
		return "Studio window is not available to verify — reopen Maka from the desktop shortcut."
	default:
		return ""
	}
}

func VerifySummary(checks []VerifyCheck) string {
	if VerifyChecksOK(checks) {
		return "Relay and studio checks passed."
	}
	for _, c := range checks {
		if c.Ok {
			continue
		}
		if hint := VerifyHint(c.Name, false, c.Detail); hint != "" {
			return hint
		}
	}
	return "One or more relay checks failed — expand Diagnostics for details."
}
