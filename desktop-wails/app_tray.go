package main

import (
	_ "embed"

	"github.com/n0social/maka-streaming-software/desktop-wails/internal/diagnostics"
	"github.com/n0social/maka-streaming-software/desktop-wails/internal/tray"
	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

//go:embed trayicons/tray.png
var trayIconPNG []byte

//go:embed trayicons/icon-16.png
var trayIcon16PNG []byte

func (a *App) wireTray() {
	if a.tray == nil {
		icon := tray.TrayIconBytes(trayIconPNG, trayIcon16PNG)
		a.tray = tray.New(icon)
	}
	a.tray.Bind(a.ctx, a.trayShowMain, a.trayHideMain, a.trayQuit)
	a.tray.Start()
	a.syncTrayLiveState()
}

func (a *App) trayShowMain() {
	if a.ctx == nil {
		return
	}
	wailsruntime.WindowUnminimise(a.ctx)
	wailsruntime.WindowShow(a.ctx)
}

func (a *App) trayHideMain() {
	if a.ctx == nil {
		return
	}
	wailsruntime.WindowHide(a.ctx)
}

func (a *App) trayQuit() {
	if a.ctx == nil {
		return
	}
	a.prepareQuitHandshake()
	a.tray.Quit()
	wailsruntime.Quit(a.ctx)
}

func (a *App) relayIsLive() bool {
	return a.relay.GetSnapshot().Lifecycle == "live"
}

func (a *App) minimizeToTrayWhileLiveEnabled() bool {
	s := a.settings.Get()
	v, ok := s["minimizeToTrayWhileLive"].(bool)
	return ok && v
}

func (a *App) maybeMinimizeToTrayOnClose() bool {
	if a.ctx == nil || a.tray == nil || !a.tray.Ready() {
		return false
	}
	if !a.minimizeToTrayWhileLiveEnabled() || !a.relayIsLive() {
		return false
	}
	wailsruntime.WindowHide(a.ctx)
	if a.diag != nil {
		a.diag.Record(diagnostics.Level("info"), "tray.minimize", "Minimized to tray while live", "", nil)
	}
	return true
}

func (a *App) syncTrayLiveState() {
	if a.tray == nil {
		return
	}
	a.tray.SetLive(a.relayIsLive())
	a.tray.RebuildMenu()
}