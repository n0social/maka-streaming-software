package main

import "github.com/n0social/maka-streaming-software/desktop-wails/internal/gpu"

// ListGpuOptions — ipc system:list-gpu-options (settings video tab).
func (a *App) ListGpuOptions() []gpu.Option {
	return gpu.ListOptions()
}