//go:build windows

package gpu

import (
	"context"
	"strings"
	"time"

	"github.com/n0social/maka-streaming-software/desktop-wails/internal/winproc"
)

// platformListOptions enumerates adapters via Win32_VideoController (same query as Electron gpu-info.ts).
func platformListOptions() []Option {
	options := []Option{systemDefault}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	cmd := winproc.CommandContext(
		ctx,
		"powershell.exe",
		"-NoProfile",
		"-Command",
		"Get-CimInstance Win32_VideoController | Where-Object { $_.Name } | Select-Object -ExpandProperty Name",
	)
	out, err := cmd.Output()
	if err != nil {
		return windowsFallback(options)
	}
	lines := strings.Split(strings.ReplaceAll(string(out), "\r\n", "\n"), "\n")
	names := make([]string, 0, len(lines))
	for _, line := range lines {
		if t := strings.TrimSpace(line); t != "" {
			names = append(names, t)
		}
	}
	if len(names) == 0 {
		return windowsFallback(options)
	}
	return appendVideoControllers(options, names)
}