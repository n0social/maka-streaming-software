package main

import (
	"github.com/n0social/maka-streaming-software/desktop-wails/internal/addonsettings"
)

// GetAddonSettings — ipc addons:get-settings (custom RTMP + backup ingest for go-live failover).
func (a *App) GetAddonSettings(addonId string) map[string]any {
	s, err := addonsettings.Load(addonId)
	if err != nil {
		return map[string]any{}
	}
	return addonsettings.SnapshotForUI(s)
}

// SetAddonSettings — ipc addons:set-settings (persists beside Electron userData/addons/<id>/settings.json).
func (a *App) SetAddonSettings(addonId string, partial map[string]any) map[string]any {
	if _, err := addonsettings.Save(addonId, partial); err != nil {
		return map[string]any{"ok": false, "message": err.Error()}
	}
	return map[string]any{"ok": true, "message": "Addon settings saved"}
}