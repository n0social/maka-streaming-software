package main

import (
	"context"
	"time"

	"github.com/n0social/maka-streaming-software/desktop-wails/internal/appmeta"
	"github.com/n0social/maka-streaming-software/desktop-wails/internal/diagnostics"
	"github.com/n0social/maka-streaming-software/desktop-wails/internal/startuplog"
	"github.com/n0social/maka-streaming-software/desktop-wails/internal/updater"
	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

func (a *App) wireAutoUpdate() {
	if a.updates != nil {
		a.updates.SetEmit(a.emitUpdateStatus)
	}
}

func (a *App) emitUpdateStatus(st updater.Status) {
	if a.ctx != nil {
		wailsruntime.EventsEmit(a.ctx, "app:update-status", st.ToMap())
	}
	if a.diag == nil {
		return
	}
	detail := map[string]any{}
	if st.Progress > 0 {
		detail["progress"] = st.Progress
	}
	if st.Message != "" {
		detail["message"] = st.Message
	}
	msg := "Update " + st.State
	if st.Version != "" {
		msg += " v" + st.Version
	}
	a.diag.Record(diagnostics.Level("info"), "app.update", msg, "", detail)
}

func (a *App) GetUpdateStatus() map[string]any {
	if a.updates == nil {
		return map[string]any{"state": "idle"}
	}
	return a.updates.GetStatus().ToMap()
}

func (a *App) CheckForUpdates() map[string]any {
	if a.updates == nil {
		return a.GetUpdateStatus()
	}
	ctx := context.Background()
	if a.ctx != nil {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(a.ctx, 45*time.Second)
		defer cancel()
	}
	return a.updates.Check(ctx).ToMap()
}

func (a *App) DownloadUpdate() map[string]any {
	if a.updates == nil {
		return a.GetUpdateStatus()
	}
	ctx := context.Background()
	if a.ctx != nil {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(a.ctx, 30*time.Minute)
		defer cancel()
	}
	return a.updates.Download(ctx).ToMap()
}

func (a *App) InstallUpdate() {
	if a.updates == nil {
		return
	}
	path, ok := a.updates.InstallerPath()
	if !ok {
		a.OpenExternal(a.updates.PendingReleasePage())
		return
	}
	if err := launchUpdateInstaller(path); err != nil {
		a.emitUpdateStatus(updater.Status{State: "error", Message: err.Error()})
		a.OpenExternal(a.updates.PendingReleasePage())
		return
	}
	a.prepareQuitHandshake()
	if a.ctx != nil {
		wailsruntime.Quit(a.ctx)
	}
}

func (a *App) autoCheckUpdatesOnStartup() {
	time.Sleep(updateCheckStartupDelay)
	startuplog.Mark("update.autocheck.begin")
	if a.ctx == nil || a.updates == nil {
		return
	}
	s := a.settings.Get()
	if v, ok := s["autoCheckUpdatesOnStartup"].(bool); ok && !v {
		return
	}
	if !updater.IsPackaged() {
		return
	}
	_ = a.CheckForUpdates()
}

func newUpdateService() *updater.Service {
	return updater.NewService(updater.Options{
		CurrentVer: appmeta.MakaLightProductVersion,
	})
}
