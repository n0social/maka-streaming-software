# MakaLight 1:1 port status (Electron baseline audit)

**Audit date:** 2025-12-11  
**Branch:** `cursor/makalight-port-audit-c0c7` (from `origin/main`)  
**Auditor scope:** Compare shipping **Electron** studio behavior to **MakaLight** (`desktop-wails`) at the same renderer revision, using the latest Electron release **without** addon marketplace UI.

Related: [makalight-electron-parity.md](./makalight-electron-parity.md), [makalight-ipc-gaps.md](./makalight-ipc-gaps.md), [makalight-port-checklist.md](./makalight-port-checklist.md), PR [#92](https://github.com/n0social/maka-streaming-software/pull/92) (relay parity, open).

---

## Phase A — Electron baseline (no marketplace UI)

| Field | Value |
| --- | --- |
| **Shipping Electron tag** | [`v2.8.3`](https://github.com/n0social/maka-streaming-software/releases/tag/v2.8.3) |
| **Tag commit** | `cad241ba099c2b46b0c31121989d376b9274c673` |
| **`package.json` version** | `2.8.3` |
| **Installer asset** | `Maka-Setup-2.8.3.exe` |
| **Relay bundled** | Open MAKA.relay **0.1.1** in `relay/` (no closed `MAKArelay.exe`) |

**Monorepo `main` HEAD (MakaLight release line):** `4748e76f96c4c433984d2a3fbca02285f2237923` — tag [`makalight-v0.1.4`](https://github.com/n0social/maka-streaming-software/releases/tag/makalight-v0.1.4).

### Marketplace / addon UI on Electron baseline

Marketplace is **not shown** in shipping studio builds:

| Evidence | Detail |
| --- | --- |
| Commit | `342c028` — *Hold the addon marketplace out of the first studio build* (ancestor of **v2.8.3** and **main**) |
| Renderer | `initMarketplace` import and call **commented out** in `src/renderer/app.ts` |
| DOM | Sidebar block + `marketplace-dialog` wrapped in HTML comments in `src/renderer/app.html` |
| CI | `npm run test:studio-wiring` strips comments and asserts **no** `btn-open-marketplace` / `Addon Marketplace` in visible studio HTML |
| Main process | `addons:list-marketplace` / `addon-host` **still exist** (API for a future build); baseline **UX** is “no marketplace” |

Open branch `cursor/hide-addon-marketplace-c0c7` points at the same commit (`342c028`); there is no additional hide work on `main` beyond that.

### MakaLight embedded `frontend/dist` on `main` (marketplace DOM)

| Check | Result |
| --- | --- |
| **Committed `desktop-wails/frontend/dist/index.html` on `main`** | ~197-byte **preview stub**, not the full studio HTML — **stale vs `out/renderer`** until `npm run makalight:bundle` runs in CI/release |
| **Full bundle after `makalight:bundle` (local, not committed here)** | Same as Electron: marketplace markup only inside **HTML comments** — **not** in the live DOM; `initMarketplace` not wired in JS bundle |
| **CSS** | `.marketplace-*` rules remain in `app-*.css` (harmless; no matching visible nodes) |

**Conclusion:** Neither Electron **v2.8.3** nor a correctly synced MakaLight dist should show marketplace UI. If installers ship the stub `index.html` only, that is a **release/sync defect**, not intentional marketplace surfacing.

---

## Architecture (comparison frame)

| Layer | Electron (`v2.8.3`) | MakaLight (`main` / `0.1.4`) |
| --- | --- | --- |
| UI bundle | `out/renderer` (Chromium) | `desktop-wails/frontend/dist` (WebView2) — **intended 1:1** via `makalight:sync` |
| Bridge | `src/preload/index.ts` → `window.maka` | `frontend/maka-bridge.js` → `window.go.main.App` |
| Main | `src/main/index.ts` (`ipcMain` + Node) | Go `App` + `runtime.EventsEmit` |
| Relay child | `src/main/relay.ts` | `internal/relay/manager.go` |

**Bridge surface:** `npm run verify:makalight-parity` enforces identical `MakaBridge` keys between preload and `maka-bridge.js` (Wails-only extra: `onShellStream`). All keys are **callable** in MakaLight; many bind to **stubs** in `app_stubs.go`.

---

## Status legend

| Status | Meaning |
| --- | --- |
| **Working** | Go (or shared renderer) implements Electron-shaped behavior for studio use |
| **Partial** | Implemented with known platform or fidelity gaps |
| **Not working** | Wired in bridge but fails or misleads in the field (regressions) |
| **Not ported** | Electron main has behavior; MakaLight stub or absent backend |
| **N/A baseline** | Intentionally absent or deprecated on **both** (e.g. in-app browser mode) |

---

## Subsystem matrices

### 1. Relay, WHIP, go-live backend

| Item | Electron `v2.8.3` | MakaLight `main` | Status |
| --- | --- | --- | --- |
| Open relay entry `relay/src/index.mjs` | Yes | Yes (`resolveRelayPaths`) | **Working** |
| Portable `node.exe` beside app | Installer | NSIS `node/` (0.1.4 fix) | **Working** when installer used |
| `relay:get/start/stop/refresh` | `relay.ts` | `GetRelay` / `StartRelay` / … | **Working** |
| `relay:update` events | 1.5s poll | 2s loop + emit on IPC | **Working** |
| `whip:publish` / `whip:close` | Main HTTP to relay | `PublishWhipOffer` / `CloseWhipResource` | **Working** |
| `relay:reveal` | Explorer | `RevealRelay` | **Working** |
| Auto-start on launch | `void relay.start()` | `autoStartRelay()` | **Working** |
| Lifecycle `ready` / `live` (not `running`) | Yes | Yes (0.1.4 renderer + manager) | **Working** |
| Pre-start **port 38473** / legacy exe cleanup | `terminateAllRelays()` | **Missing on `main`** | **Not working** (field: laptop stuck offline) |
| Auto-restart / health-miss recovery | `scheduleRestart` (cap 30) | **Not implemented on `main`** | **Not working** |
| `TABCAST_*` env on child | Yes | Only `MAKA_*` on `main` | **Partial** |
| `restarts` on snapshot for UI chip | Yes | Field exists; not incremented without PR #92 | **Partial** |
| Renderer WHIP / encode / go-live wizard | Shared bundle | Same bundle | **Working** (needs healthy relay) |

**P0:** Merge [PR #92](https://github.com/n0social/maka-streaming-software/pull/92) (`cleanup_windows.go`, `live_retry.go`, `TABCAST_*` parity).

### 2. Capture & window (game) audio

| Item | Electron | MakaLight | Status |
| --- | --- | --- | --- |
| `capture:list-sources` | `desktopCapturer` | Win32 enumeration (`internal/capture`) | **Partial** (Windows only; Linux `[]`) |
| `capture:set-preferred` | Tracks preference | Yes | **Working** |
| `window-audio:start/stop` | `loopback-capture` | WASAPI worker (`internal/audio`) | **Partial** (Windows; needs real-game validation) |
| `window-audio:pcm` events | IPC | `EventsEmit` base64 PCM | **Working** (shape) |
| Browse / Search tab capture | `capture:get-browse-target`, webview | Stubs | **N/A baseline** (browser mode removed from visible UI) |
| WGC / DXGI capture in Go | N/A (Chromium) | Not separate from renderer capture | **Working** via renderer `getDisplayMedia` |

### 3. Settings, shell, window chrome

| Item | Electron | MakaLight | Status |
| --- | --- | --- | --- |
| `settings:get` / `set` | `settings-store` | `internal/settings` (same AppData path) | **Working** |
| `app:get-mode` / `set-mode` / `exit-settings` | Yes | Yes + `app:mode` events | **Working** |
| `app:get-version-info` | Root `package.json` **2.8.3** | `appmeta.MakaLightProductVersion()` **0.1.4** | **Working** (correct per product) |
| `window:minimize` / `maximize` / `close` | Yes | Yes | **Working** |
| `shell:open-external` / `open-stream` / `open-home` | Yes | `app_shell.go` | **Working** |
| `onShellStream` | N/A | Wails event | **Working** (MakaLight-only hook) |
| Minimize-to-tray while live | Electron tray | Not audited as ported | **Not ported** |

### 4. Recording, scene images, local files

| Item | Electron | MakaLight | Status |
| --- | --- | --- | --- |
| `recording:pick-folder` / `save` | Native dialogs | `app_recording.go` | **Working** |
| `scene:pick-image` / `read-image-data-url` | Yes | `PickSceneImageFile` / `ReadSceneImageDataUrl` | **Working** |
| Renderer scene PNG / masks / PiP | Partial compositor | Same renderer limits | **Partial** (both) |

### 5. Platform metadata & viewer counts

| Item | Electron | MakaLight | Status |
| --- | --- | --- | --- |
| `platform:publish-metadata` | Twitch + YouTube APIs | `app_platform.go` | **Working** |
| `platform:viewers` | Helix + YouTube Data | Same HTTP helpers | **Working** |
| Twitch IRC chat overlay (`twitch-alert-feed`) | Renderer IRC | Same renderer | **Working** (no extra IPC) |

### 6. Diagnostics, QoS, verify system

| Item | Electron | MakaLight | Status |
| --- | --- | --- | --- |
| `diagnostics:list/record/clear` | Yes | `app_diagnostics.go` | **Working** |
| `diagnostics:export` | Yes | Yes | **Working** |
| `qos:export` | Score + grade | `internal/qos` | **Working** |
| `diagnostics:verify` | relay-entry, lifecycle, health, **orphans/port conflict**, studio window | relay-entry, node, lifecycle, health; **no orphan/port check** | **Partial** |
| `diagnostics:event` stream | Yes | Yes | **Working** |

### 7. Browser / embedded web studio (deprecated SKU)

| Item | Electron baseline | MakaLight | Status |
| --- | --- | --- | --- |
| `browser:*` (tabs, navigate, popout chat) | Main `BrowserManager` | `app_stubs.go` empty state | **N/A baseline** — not in visible studio; MakaLight [never ports](./makalight-port-checklist.md) |
| `layout:metrics` IPC | Main only (not in preload) | — | **N/A** |

### 8. Addons & marketplace

| Item | Electron `v2.8.3` | MakaLight | Status |
| --- | --- | --- | --- |
| Marketplace UI | **Hidden** (comments) | Same HTML when bundle synced | **N/A baseline** |
| `addons:list-marketplace` / install / panels | Main `addon-host` active | Stubs → `[]` / no-op | **Not ported** (acceptable for baseline UX) |
| `addon-runtime:*` (fetch, toast, phone-pair runtime) | Full | Stubs | **Not ported** |
| `runAddonAction` / live event dispatch | Yes | Stubs | **Not ported** |
| Bundled addons in tree | e.g. phone-cam packages | Not loaded | **Not ported** |

### 9. Updates (auto-update)

| Item | Electron | MakaLight | Status |
| --- | --- | --- | --- |
| `app:update-status` / check / download / install | `electron-updater` | Stubs (`idle` only) | **Not ported** |
| `onUpdateStatus` | Yes | Never emitted | **Not ported** |

### 10. Phone companion, vcam, GPU helpers

| Item | Electron | MakaLight | Status |
| --- | --- | --- | --- |
| `phone-pair:*` + WebRTC signaling | LAN server in addon runtime | Stubs; no events | **Not ported** |
| `vcam:*` + frame pipe | Virtual camera path | Stubs | **Not ported** |
| `system:list-gpu-options` | DXGI/vendor list | `[]` stub | **Not ported** |
| Renderer “Virtual Camera” button | Calls bridge | Calls stub | **Not working** (UI present, backend missing) |

### 11. Lifecycle / quit handshake

| Item | Electron | MakaLight | Status |
| --- | --- | --- | --- |
| `app:prepare-quit` → renderer teardown → `app:prepare-quit-done` | Yes | `onPrepareQuit` listens; `AckPrepareQuit` stub; **no emit on exit** | **Not ported** |
| Relay stop on shutdown | Yes | `shutdown()` stops relay | **Working** |

### 12. Renderer-only studio features (shared bundle)

These do not require extra Go beyond relay/settings already listed:

| Feature | Parity |
| --- | --- |
| Go Live wizard + WHIP client | Same TS — **Working** if relay healthy |
| Onboarding + setup wizard | Same TS — **Working** |
| Adaptive encode / backpressure (renderer) | Same TS — **Working** |
| Stream destinations / backup RTMP fields | Same TS + settings — **Working** |
| Encode profiles / bitrate UI | Same TS — **Working** |

---

## Bridge ↔ IPC ↔ Go mapping (summary)

Full key list: **75** methods on `MakaBridge` (+ 1 Wails-only listener). Every key exists on `maka-bridge.js`.

| Implementation bucket | Count (approx.) | Examples |
| --- | --- | --- |
| **Go implemented** | ~35 | Relay, settings, capture, window audio, recording, platform, diagnostics, shell |
| **Go stub** (`app_stubs.go`) | ~40 | Browser, addons, updates, phone, vcam, GPU, browse capture, quit ack |
| **Events emitted** | 6 channels | `relay:update`, `app:mode`, `window-audio:pcm`, `diagnostics:event`, `shell:stream` |

Electron exposes **~85** `ipcMain.handle` routes in `src/main/index.ts` (includes `addon-runtime:*`, `layout:metrics`, legacy `phone-pair` aliases). MakaLight does not need 1:1 **channel names**—only **bridge** parity, which is verified by script.

---

## Priority order for next port sprints

| Pri | Sprint theme | Rationale |
| --- | --- | --- |
| **P0** | **Relay field parity** — merge PR #92; ship **0.1.5**; re-test Sky laptop | Blocks go-live; known 0.1.4 install failures |
| **P0** | **Release dist integrity** — CI must run `makalight:bundle` before embed; fail if `index.html` is stub | Prevents shipping non-studio UI |
| **P0** | **Window/game audio** — Windows hardware matrix | Core cloud-streaming value prop |
| **P1** | **`diagnostics:verify` orphan / port 38473 checks** | Match Electron support playbook |
| **P1** | **`onPrepareQuit` WHIP teardown** | Clean end stream on exit |
| **P1** | **`listGpuOptions`** | Settings video tab empty on MakaLight |
| **P2** | **Auto-update** | Electron has `electron-updater`; MakaLight manual install today |
| **P2** | **Phone / vcam** | Optional; marketplace-gated on Electron roadmap |
| **P2** | **Addon host** | Only when marketplace UI uncomments |

**Explicitly deprioritized:** in-app browser / Search tab (`browser:*`) — deprecated on Electron baseline; keep stubs.

---

## Verification run (this audit)

| Command | Result |
| --- | --- |
| `npm run test:studio-wiring` | **pass** (marketplace not in visible HTML) |
| `cd desktop-wails && go test ./...` | **pass** |
| `npm run makalight:bundle && npm run verify:makalight-parity` | **pass** after `npm ci` (bridge + renderer hash parity) |

**Gap noted:** `origin/main` committed `frontend/dist` was **not** hash-parity with `out/renderer` until bundle — track in release pipeline, not in renderer source.

---

## Top 10 “not ported” or broken gaps (actionable)

1. **Relay port cleanup + legacy process kill** (Electron `terminateAllRelays`) — **not on `main`** → PR #92  
2. **Relay auto-restart / health-miss recovery** — **not on `main`** → PR #92  
3. **`TABCAST_*` child environment** — **not on `main`** → PR #92  
4. **In-app browser / browse capture** — intentional **never** on MakaLight; deprecated on baseline UI  
5. **Addon marketplace + install + runtime** — stubs; baseline Electron also hides UI  
6. **Auto-update (`app:update-*`)** — stubs  
7. **Phone pair WebRTC (`phone-pair:*`)** — stubs  
8. **Virtual camera pipeline (`vcam:*`)** — stubs (UI button visible)  
9. **`system:list-gpu-options`** — empty stub  
10. **`app:prepare-quit` cooperative teardown** — stub (relay still stops on process exit)

---

## References

- Electron relay: `src/main/relay.ts` @ `v2.8.3`  
- MakaLight relay: `desktop-wails/internal/relay/manager.go` @ `main`  
- Bridge: `src/preload/index.ts`, `desktop-wails/frontend/maka-bridge.js`  
- Open relay parity PR: https://github.com/n0social/maka-streaming-software/pull/92  