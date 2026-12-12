package main

import "runtime"

// Browser and studio stubs return Electron-shaped empties until each ipcMain handler is ported 1:1.

func (a *App) BrowserNavigate(url string) any    { return nil }
func (a *App) BrowserBack()                      {}
func (a *App) BrowserForward()                   {}
func (a *App) BrowserReload()                    {}
func (a *App) BrowserState() map[string]any      { return map[string]any{"url": "", "title": "", "canGoBack": false, "canGoForward": false} }
func (a *App) BrowserTabs() []any                { return []any{} }
func (a *App) BrowserNewTab(url string) any      { return nil }
func (a *App) BrowserActivateTab(id string) []any { return []any{} }
func (a *App) BrowserCloseTab(id string) []any    { return []any{} }
func (a *App) BrowserOpenPinned(presetId string) []any { return []any{} }
func (a *App) BrowserPopoutChat(url string)      {}
func (a *App) GetBrowseCaptureTarget() any       { return nil }
func (a *App) SetBrowseCaptureActive(active bool) bool { return false }

func (a *App) GetVcamCapability() map[string]any {
	return map[string]any{
		"canOutputToDevice":   false,
		"previewOnly":         false,
		"platform":            runtime.GOOS,
		"limitationMessage":   "Virtual camera is not available in Maka Studio Light yet.",
		"recommendedFallback": nil,
		"mirrorWindow":        false,
		"devicePath":          nil,
	}
}
func (a *App) OpenVcamOutput()                              {}
func (a *App) CloseVcamOutput()                             {}
func (a *App) PushVcamFrame(dataUrl string)               {}
// Addon/marketplace: Electron runs addon-host; stubs keep v2.8.3 “no marketplace UI” UX on MakaLight.
// Mapping and port triggers: docs/p2-addon-handoff.md
func (a *App) ListAddonPanels() []any                       { return []any{} }
func (a *App) ListMarketplace() []any                       { return []any{} }
func (a *App) RefreshMarketplace()                        {}
func (a *App) InstallAddon(catalogId string) error          { return nil }
func (a *App) UninstallAddon(addonId string) error          { return nil }
func (a *App) SetAddonEnabled(addonId string, enabled bool) error { return nil }
func (a *App) ReloadAddons() []any                          { return []any{} }
func (a *App) GetAddonPreloadPath() string                  { return "" }
func (a *App) GetAddonSettings(addonId string) map[string]any { return map[string]any{} }
func (a *App) SetAddonSettings(addonId string, partial map[string]any) map[string]any { return partial }
func (a *App) DispatchAddonLiveEvent(event map[string]any, ctx map[string]any) []any { return []any{} }
func (a *App) RunAddonAction(addonId, actionId string, ctx map[string]any) map[string]any {
	return map[string]any{"ok": false}
}
func (a *App) GetUpdateStatus() map[string]any {
	return map[string]any{"state": "idle"}
}
func (a *App) CheckForUpdates() map[string]any  { return a.GetUpdateStatus() }
func (a *App) DownloadUpdate() map[string]any { return a.GetUpdateStatus() }
func (a *App) InstallUpdate()                   {}
func (a *App) GetPhonePair() map[string]any {
	return map[string]any{
		"status":     "waiting",
		"pairUrl":    nil,
		"lanAddress": nil,
		"port":       38474,
	}
}
func (a *App) SubmitPhoneWebrtcAnswer(answer map[string]any) map[string]any { return map[string]any{"ok": false} }
func (a *App) GetPhoneWebRtcIceServers() []any  { return []any{} }