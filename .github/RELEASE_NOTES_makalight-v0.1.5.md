# MakaLight v0.1.5

## What's new since v0.1.4

- **Relay parity (Electron)** — Port 38473 / legacy relay cleanup, `TABCAST_*` child environment, health-miss auto-restart with UI `restarts` chip (PR #92).
- **Graceful exit** — Cooperative `prepare-quit` waits for renderer WHIP teardown before shutdown (PR #94).
- **Release CI guard** — Bundled `frontend/dist` integrity + relay orphan diagnostics in `verify` (PR #95).
- **GPU settings** — Video settings GPU dropdown lists real Windows adapters via `ListGpuOptions` (PR #96).

## Install

Download **MakaLight-amd64-installer.exe** from this release (not portable `MakaLight.exe` only) so relay and portable Node install correctly.

## Test focus (Sky)

1. Relay reaches **Ready** / **Live** after install (not stuck offline).
2. Quit while streaming — WHIP tears down without orphan processes.
3. Settings → Video → GPU preference shows your adapter names.