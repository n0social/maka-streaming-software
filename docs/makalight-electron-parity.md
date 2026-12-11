# MakaLight ↔ Electron parity matrix

Comparison of the **full Electron app** (`src/main` + preload) and **MakaLight** (`desktop-wails` + embedded renderer).

## Architecture

| Layer | Electron | MakaLight |
|-------|----------|-----------|
| UI | Chromium renderer (`out/renderer`) | Same bundle (`desktop-wails/frontend/dist`) |
| Bridge | `src/preload/index.ts` → `contextBridge` | `frontend/maka-bridge.js` → `window.go.main.App` |
| Main | Node `ipcMain` handlers in `src/main/index.ts` | Go methods on `App`, events via `runtime.EventsEmit` |

## Relay lifecycle

| Behavior | Electron (`src/main/relay.ts`) | MakaLight (`internal/relay/manager.go`) |
|----------|-------------------------------|----------------------------------------|
| Entry resolution | `openRelayEntry()` → dev or `resources/relay/src/index.mjs` | `resolveRelayPaths()` → exe-adjacent `relay/src/index.mjs` or repo walk |
| Node runtime | `ELECTRON_RUN_AS_NODE` or system `node` | `node/node.exe` beside `MakaLight.exe` or PATH |
| Env vars | `MAKA_*` + `TABCAST_*`, `RELAY_VERSION`, `NODE_PATH` | Same (**TABCAST_* added** in parity PR) |
| Pre-start cleanup | Legacy exes, tray PS scripts, port 38473 listeners | Windows: `cleanup_windows.go` (**parity PR**) |
| Auto-start on app open | `void relay.start()` in `index.ts` | `autoStartRelay()` in `app_relay.go` |
| Polling | 1.5s after ready | 2s `emitRelayLoop` + refresh on IPC |
| Auto-restart | Up to 30, exponential backoff | **Parity PR** |
| Health miss restart | 3 consecutive misses | **Parity PR** |
| WHIP publish | Main fetches token, POST `/whip` | `PublishWhipOffer` → `Manager.PublishWhip` |
| Stop | POST `/stop` + process tree kill | POST `/stop` + terminate stale listeners |

## IPC / bridge methods

Legend: **Full** = behavior matches Electron for studio use; **Stub** = callable, empty/no-op; **Partial** = implemented with known limits.

| Method | Electron | MakaLight |
|--------|----------|-----------|
| `getRelay` / `startRelay` / `stopRelay` / `refreshRelay` | Full | Full |
| `onRelayUpdate` | Full | Full (`relay:update`) |
| `publishWhipOffer` / `closeWhipResource` | Full | Full |
| `revealRelay` | Full | Full |
| `verifySystem` | Full (incl. browser window) | Partial (no separate browser window check) |
| `listDiagnostics` / `recordDiagnostic` / `clearDiagnostics` | Full | Full |
| `exportDiagnostics` / `exportQosBundle` | Full | Full |
| `getSettings` / `setSettings` | Full | Full (`internal/settings`) |
| `listCaptureSources` / `setPreferredCaptureSource` | Full | Full (`internal/capture`) |
| `startWindowAudio` / `stopWindowAudio` / `onWindowAudioPcm` | Full | Partial (Windows-focused) |
| `getPlatformViewers` / `publishPlatformMetadata` | Full | Full |
| `pickRecordingFolder` / `saveRecording` / scene image pickers | Full | Full (`app_recording.go`) |
| `getVersionInfo` | Full | Full |
| `windowMinimize` / `maximize` / `close` | Full | Full |
| `openExternal` / `openStream` / `openHome` | Full | Full (`app_shell.go`) |
| Browser/* tabs, navigate | Full | Stub |
| Addons / marketplace / phone / vcam / updates | Full | Stub |
| `onPrepareQuit` / `ackPrepareQuit` | Full | Stub (no quit handshake yet) |

## Likely root cause: relay not working on 0.1.4

1. **Port conflict** — Previous MAKArelay/TabcastRelay or stray listener on **38473** without Electron-style cleanup.
2. **Install layout** — `relay/` or `node/node.exe` not adjacent to `MakaLight.exe` (Verify System → relay-entry / relay-node).
3. **No auto-restart** — Transient relay crash left chip in `error` until manual restart (addressed in parity PR).

## Commands

```bash
git fetch origin main
cd desktop-wails && go test ./...
npm run makalight:bundle && npm run verify:makalight-parity
```

See also: [makalight-ipc-gaps.md](./makalight-ipc-gaps.md) for prioritized backlog.