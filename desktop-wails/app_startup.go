package main

import (
	"context"

	"github.com/n0social/maka-streaming-software/desktop-wails/internal/startuplog"
)

func (a *App) onDomReady(ctx context.Context) {
	startuplog.Mark("dom_ready")
	_ = ctx
}