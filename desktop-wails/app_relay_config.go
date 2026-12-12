package main

import (
	"context"
	"time"

	"github.com/n0social/maka-streaming-software/desktop-wails/internal/diagnostics"
	"github.com/n0social/maka-streaming-software/desktop-wails/internal/relay"
)

func relayLifecycleReady(lifecycle string) bool {
	return lifecycle == "ready" || lifecycle == "live"
}

func (a *App) syncRelayConfigFromSettings() {
	if a == nil || a.ctx == nil || a.relay == nil || a.settings == nil {
		return
	}
	snap := a.relay.GetSnapshot()
	if !relayLifecycleReady(snap.Lifecycle) {
		return
	}
	body := relay.BuildConfigFromSettings(a.settings.Get())
	ctx, cancel := context.WithTimeout(a.ctx, 8*time.Second)
	defer cancel()
	if err := a.relay.PostConfig(ctx, body); err != nil {
		if a.diag != nil {
			a.diag.Record(diagnostics.Level("warn"), "relay.config-sync", err.Error(), "", map[string]any{"profile": body["profile"]})
		}
		return
	}
	if a.diag != nil {
		a.diag.Record(diagnostics.Level("info"), "relay.config-sync", "Posted encode/GPU settings to relay /config", "", map[string]any{
			"profile": body["profile"], "gpuPreference": body["gpuPreference"],
		})
	}
}

func (a *App) maybeSyncRelayConfigOnLifecycleChange(prev, next string) {
	if relayLifecycleReady(next) && !relayLifecycleReady(prev) {
		go a.syncRelayConfigFromSettings()
	}
}
