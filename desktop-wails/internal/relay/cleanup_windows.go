//go:build windows

package relay

import (
	"context"
	"net/http"
	"time"

	"github.com/n0social/maka-streaming-software/desktop-wails/internal/winproc"
)

var legacyRelayExeNames = []string{"MAKArelay.exe", "TabcastRelay.exe"}

func killProcessImage(image string) {
	_, _ = winproc.Command("taskkill", "/IM", image, "/F", "/T").CombinedOutput()
}

func killOrphanRelayTrays() {
	script := `
Get-CimInstance Win32_Process -Filter "Name='powershell.exe' OR Name='pwsh.exe'" -ErrorAction SilentlyContinue |
Where-Object { $_.CommandLine -match '(MAKArelay|TabcastRelay).*tray\.ps1' } |
ForEach-Object { Stop-Process -Id $_.ProcessId -Force -ErrorAction SilentlyContinue }`
	_, _ = winproc.Command("powershell.exe", "-NoProfile", "-Command", script).CombinedOutput()
}

func killListenersOnPort(port int) {
	script := `
Get-NetTCPConnection -LocalPort ` + itoa(port) + ` -State Listen -ErrorAction SilentlyContinue |
ForEach-Object { Stop-Process -Id $_.OwningProcess -Force -ErrorAction SilentlyContinue }`
	_, _ = winproc.Command("powershell.exe", "-NoProfile", "-Command", script).CombinedOutput()
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [12]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}

func relayHealthy(client *http.Client) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	_, err := fetchJSON(ctx, client, BaseURL+HealthPath)
	return err == nil
}

// terminateStaleRelayListeners frees port DefaultPort before spawning a new relay child.
// ownedPid is the current manager-owned relay PID (0 if none).
func terminateStaleRelayListeners(ctx context.Context, ownedPid int) {
	client := &http.Client{Timeout: requestTimeout}
	_ = postJSON(ctx, client, BaseURL+StopPath, nil)
	select {
	case <-ctx.Done():
		return
	case <-time.After(400 * time.Millisecond):
	}

	if ownedPid > 0 {
		_, _ = winproc.Command("taskkill", "/PID", itoa(ownedPid), "/F", "/T").CombinedOutput()
	}

	killOrphanRelayTrays()
	for _, image := range legacyRelayExeNames {
		killProcessImage(image)
	}
	killListenersOnPort(DefaultPort)
	killOrphanRelayTrays()

	deadline := time.Now().Add(8 * time.Second)
	for time.Now().Before(deadline) {
		if !relayHealthy(client) {
			killOrphanRelayTrays()
			return
		}
		_ = postJSON(ctx, client, BaseURL+StopPath, nil)
		killOrphanRelayTrays()
		for _, image := range legacyRelayExeNames {
			killProcessImage(image)
		}
		killListenersOnPort(DefaultPort)
		select {
		case <-ctx.Done():
			return
		case <-time.After(350 * time.Millisecond):
		}
	}
}