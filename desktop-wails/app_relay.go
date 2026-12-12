package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"

	"github.com/n0social/maka-streaming-software/desktop-wails/internal/diagnostics"
	"github.com/n0social/maka-streaming-software/desktop-wails/internal/relay"
	"github.com/n0social/maka-streaming-software/desktop-wails/internal/startuplog"
	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	startuplog.Mark("startup.begin")
	a.wireAutoUpdate()
	go a.emitRelayLoop()
	go a.autoStartRelay()
	go a.autoCheckUpdatesOnStartup()
	startuplog.Mark("startup.handlers_scheduled")
}

func (a *App) autoStartRelay() {
	if a.ctx == nil {
		return
	}
	go func() {
		// Let the webview subscribe to relay:update before we auto-start (matches Electron ordering).
		time.Sleep(relayAutoStartSubscribeDelay)
		stopEmit := make(chan struct{})
		go func() {
			ticker := time.NewTicker(500 * time.Millisecond)
			defer ticker.Stop()
			for {
				select {
				case <-stopEmit:
					return
				case <-ticker.C:
					a.emitRelaySnapshotOnce()
				}
			}
		}()
		startuplog.Mark("relay.autostart.begin")
		snap := a.StartRelay()
		startuplog.Mark("relay.autostart.done")
		close(stopEmit)
		a.emitRelaySnapshotOnce()
		if snap.Lifecycle != "ready" && snap.Lifecycle != "live" {
			msg := fmt.Sprint(snap.Error)
			if msg == "" || msg == "<nil>" {
				msg = fmt.Sprintf("relay lifecycle %q after auto-start", snap.Lifecycle)
			}
			detail := map[string]any{"lifecycle": snap.Lifecycle}
			for k, v := range a.relay.LaunchContext() {
				detail[k] = v
			}
			a.diag.Record(diagnostics.Level("error"), "relay.autostart", msg, "", detail)
		}
	}()
}

func (a *App) shutdown(ctx context.Context) {
	a.prepareQuitHandshake()
	a.winAudio.Stop()
	stopCtx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	_ = a.relay.Stop(stopCtx)
}

func (a *App) emitRelaySnapshot() {
	if a.ctx == nil {
		return
	}
	wailsruntime.EventsEmit(a.ctx, "relay:update", a.relay.GetSnapshot())
}

// RevealRelay — ipc relay:reveal (Explorer / file manager).
func (a *App) RevealRelay() string {
	path := a.relay.EntryPath()
	if path == "" {
		return ""
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		abs = path
	}
	revealPathInShell(abs)
	return abs
}

func revealPathInShell(target string) {
	switch runtime.GOOS {
	case "windows":
		_ = exec.Command("explorer", "/select,", target).Start()
	case "darwin":
		_ = exec.Command("open", "-R", target).Start()
	default:
		_ = exec.Command("xdg-open", filepath.Dir(target)).Start()
	}
}

// VerifySystem — ipc diagnostics:verify (relay-focused; matches studio onboarding).
func (a *App) VerifySystem() map[string]any {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	entry := a.relay.EntryPath()
	entryOk := entry != ""
	if entryOk {
		if st, err := os.Stat(entry); err != nil || st.IsDir() {
			entryOk = false
		}
	}
	launch := a.relay.LaunchContext()
	nodeOk := launch["nodeBin"] != ""
	nodeDetail := launch["nodeBin"]
	if !nodeOk {
		nodeDetail = launch["nodeError"]
		if nodeDetail == "" {
			nodeDetail = "node\\node.exe not found beside MakaLight.exe"
		}
	}

	snap := a.relay.GetSnapshot()
	ownedPid := relay.OwnedPIDFromSnapshot(snap)
	orphan := relay.DetectOrphanRelayProcesses(ownedPid)
	health := relay.ProbeRelayHealth(ctx, nil, relay.BaseURL)

	checkRows := relay.BuildRelaySelfChecks(relay.SelfCheckInput{
		EntryPath:  entry,
		NodeOK:     nodeOk,
		NodeDetail: nodeDetail,
		Snapshot:   snap,
		OwnedPID:   ownedPid,
		Orphan:     orphan,
		Health:     health,
		StudioOpen: true,
	})
	// relay-entry / relay-binary must reflect stat(), not path string alone
	for i := range checkRows {
		switch checkRows[i].Name {
		case "relay-entry", "relay-binary":
			checkRows[i].Ok = entryOk
		}
	}

	ok := relay.VerifyChecksOK(checkRows)
	outChecks := make([]map[string]any, len(checkRows))
	for i, c := range checkRows {
		outChecks[i] = map[string]any{
			"name":   c.Name,
			"ok":     c.Ok,
			"detail": c.Detail,
		}
	}
	level := diagnostics.Level("info")
	msg := "Verification passed"
	if !ok {
		level = diagnostics.Level("warn")
		msg = "Verification failed"
	}
	a.diag.Record(level, "verify", msg, "", map[string]any{"checks": outChecks})

	return map[string]any{
		"ok":          ok,
		"checks":      outChecks,
		"snapshot":    snap,
		"diagnostics": a.diag.Recent(20),
	}
}
