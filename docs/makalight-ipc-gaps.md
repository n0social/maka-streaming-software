# MakaLight IPC gaps (Electron vs Wails)

Side-by-side of `window.maka` (`src/preload/index.ts` → `desktop-wails/frontend/maka-bridge.js` → Go `App`).

**Bridge:** All preload `MakaBridge` keys exist on `maka-bridge.js` (+ Wails-only `onShellStream`). Enforced by `npm run verify:makalight-parity`.

Historical: P0 lifecycle/version fixes landed in **0.1.2** (`appmeta`, lifecycle poll, renderer version refresh).

## Priority table

| Pri | Gap | Symptom | Electron | MakaLight | Files |
|-----|-----|---------|----------|-----------|-------|
| **P0** | Port 38473 / legacy MAKArelay cleanup before spawn | `/health` never responds; chip stuck after old install | `terminateAllRelays()` — `src/main/relay.ts` | **Fixed** `terminateStaleRelayListeners` (Windows) | `internal/relay/cleanup_windows.go`, `manager.go` |
| **P0** | Relay auto-restart + 3× health-miss recovery | Relay dies; Go Live recovery fails; no `rN` in chip | `scheduleRestart` cap 30 — `relay.ts` | **Fixed** `live_retry.go`, `Manager.scheduleRestart` | `internal/relay/manager.go` |
| **P0** | `TABCAST_*` env parity on relay child | Wrong WHIP URL for legacy relay scripts | `resolveLaunch()` — `relay.ts` | **Fixed** on spawn | `internal/relay/manager.go` |
| **P0** | Install layout `relay/` + `node/node.exe` | Verify fails `relay-entry` / `relay-node` | `resources/relay` | Exe-adjacent paths + `VerifySystem` | `manager.go`, `app_relay.go` |
| **P0** | Window/game audio capture | Flat meters / no desktop audio | Full IPC | **Partial** — `internal/audio` + staged `window-audio/` (Windows real-game validation) | `app.go`, `internal/audio/*`, `makalight-stage.mjs` |
| **P1** | Main-process relay diagnostics | Thin support bundle | `recordDiagnostic` in `relay.ts` | Autostart `relay.autostart` + renderer QoS | `app_relay.go`, `app_diagnostics.go` |
| **P1** | `onPrepareQuit` graceful teardown | WHIP torn down on exit | `app:prepare-quit` round-trip | Stub only | `app_stubs.go` |
| **P1** | GPU list / encoder settings helpers | Empty GPU dropdown | `system:list-gpu-options` | Stub | `app_stubs.go` |
| **P2** | Browser, addons, phone, vcam, updates | N/A studio SKU | Full | Stubs | `app_stubs.go` — addon detail: [p2-addon-handoff.md](./p2-addon-handoff.md) |

## Renderer (`src/renderer/app.ts`)

- `onRelayUpdate`, `startRelay`, `refreshRelay`, WHIP publish/close — **same bundle** in both shells.
- Relay chip uses `snapshot.restarts` when not ready/live — requires manager to populate (**fixed**).
- `verifySystem()` checks relay entry, node, lifecycle, health — `App.VerifySystem`.

## Verify

```bash
cd desktop-wails && go test ./...
npm run verify:makalight-parity   # after makalight:bundle
```

Matrix: [makalight-electron-parity.md](./makalight-electron-parity.md).