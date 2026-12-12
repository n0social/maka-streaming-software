package main

// GetStudioPortFlags — renderer uses this to hide UI for bridge methods still in app_stubs.go.
func (a *App) GetStudioPortFlags() map[string]any {
	return map[string]any{
		"virtualCamera":           false,
		"phonePair":               false,
		"autoUpdate":              false,
		"minimizeToTrayWhileLive": false,
	}
}
