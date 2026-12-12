package main

import (
	"context"
	"time"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

const prepareQuitTimeout = 6 * time.Second

// prepareQuitHandshake emits app:prepare-quit once per process exit and waits for AckPrepareQuit
// (renderer WHIP / recording teardown), matching Electron shutdownApp in src/main/index.ts.
func (a *App) prepareQuitHandshake() {
	a.prepareQuitOnce.Do(func() {
		ack := make(chan struct{}, 1)
		a.prepareQuitMu.Lock()
		a.prepareQuitAck = ack
		a.prepareQuitMu.Unlock()

		if a.ctx != nil {
			wailsruntime.EventsEmit(a.ctx, "app:prepare-quit")
		}

		select {
		case <-ack:
		case <-time.After(prepareQuitTimeout):
		}

		a.prepareQuitMu.Lock()
		a.prepareQuitAck = nil
		a.prepareQuitMu.Unlock()
	})
}

// AckPrepareQuit — ipc app:prepare-quit-done (renderer finished teardownLiveSession).
func (a *App) AckPrepareQuit() {
	a.prepareQuitMu.Lock()
	ack := a.prepareQuitAck
	a.prepareQuitMu.Unlock()
	if ack == nil {
		return
	}
	select {
	case ack <- struct{}{}:
	default:
	}
}

func (a *App) beforeClose(_ context.Context) bool {
	if a.maybeMinimizeToTrayOnClose() {
		return true
	}
	a.prepareQuitHandshake()
	return false
}