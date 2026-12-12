# MakaLight functionality port task list

Living inventory of **studio controls** and **bridge methods**: what works on **MakaLight** (`desktop-wails`, tag line **0.1.6**), against the shipping **Electron** baseline **[v2.8.3](https://github.com/n0social/maka-streaming-software/releases/tag/v2.8.3)** (renderer bundle parity via `npm run makalight:bundle`).

Related: [makalight-port-status.md](./makalight-port-status.md), [makalight-ipc-gaps.md](./makalight-ipc-gaps.md), [wiring-audit.md](./wiring-audit.md), [studio-settings-inventory.md](./studio-settings-inventory.md).

---

## Status legend

| Status | Meaning |
| --- | --- |
| **Working** | End-to-end for studio use on MakaLight (Go or renderer-only). |
| **Partial** | Wired; known fidelity or platform limits. |
| **Stub** | `window.maka` callable; Go returns empty/no-op (`app_stubs.go`). |
| **Renderer-only** | No extra Go beyond settings/relay; shared TS bundle. |
| **N/A baseline** | Hidden or deprecated on Electron v2.8.3 UI (e.g. in-app browser). |

## Priority legend

| Pri | Meaning |
| --- | --- |
| **P0** | Blocks confident daily streaming on Sky laptop (go-live, capture, audio, core controls). |
| **P1** | Important parity; workaround exists. |
| **P2** | Marketplace, phone, full vcam driver, tray — post-baseline. |

---

## Architecture map

| Layer | Electron v2.8.3 | MakaLight 0.1.6 |
| --- | --- | --- |
| UI | `out/renderer` | `desktop-wails/frontend/dist` (same bundle after sync) |
| Bridge | `src/preload/index.ts` → `window.maka` | `frontend/maka-bridge.js` → `window.go.main.App` |
| Main | `src/main/index.ts` (`ipcMain`) | Go `App` + `runtime.EventsEmit` |
| Relay | `src/main/relay.ts` | `internal/relay/manager.go` |

**Parity gate:** `npm run verify:makalight-parity` (all preload keys present on `maka-bridge.js`).

---

## Top bar

| Control | DOM / handler | Light status | Electron IPC | Go method | Pri |
| --- | --- | --- | --- | --- | --- |
| Brand / version | `#app-version-label`, `#app-version-trailing` | **Working** | `app:get-version-info` | `GetVersionInfo` | P2 |
| Relay chip | `#relay-chip`, `onRelayUpdate` | **Working** | `relay:*` | `GetRelay`, `StartRelay`, … | P0 |
| Help `?` | `#btn-help` → `openHome` | **Working** | `shell:open-home` | `OpenHome` | P2 |
| Settings gear | `#btn-settings` | **Working** | `app:set-mode` / `exit-settings` | `SetMode`, `ExitSettingsMode` | P1 |
| Window chrome | `#btn-win-min/max/close` | **Working** | `window:*` | `WindowMinimize`, `WindowMaximize`, `WindowClose` | P1 |
| Intro splash Stream | `#app-intro-stream` | **N/A** (skipped on Light) | — | `isMakaLightShell()` auto-enters studio | P1 |
| Auto-update banner | `#update-banner` | **Working** | `app:update-*` | `CheckForUpdates`, … (`app_update.go`) | P1 |

---

## Scenes (left sidebar)

| Control | DOM / handler | Light status | Electron IPC | Go method | Pri |
| --- | --- | --- | --- | --- | --- |
| Built-in scene rows | `#scene-gameplay` … `#scene-ending`, `selectScene()` | **Renderer-only** | (settings persist) | `GetSettings` / `SetSettings` | P0 |
| Active highlight | `data-scene`, `highlightSceneSelection` | **Renderer-only** | — | — | P0 |
| Add custom scene | `#btn-add-scene-alt` | **Renderer-only** | — | `customScenes` in settings | P0 |
| Scene ⋯ menu / timers | `#scene-image-menu-dialog` | **Renderer-only** | — | — | P1 |
| Pick scene image | `pickSceneImageFile` | **Working** | `scene:pick-image` | `PickSceneImageFile` | P0 |
| Read image data URL | `readSceneImageDataUrl` | **Working** | `scene:read-image-data-url` | `ReadSceneImageDataUrl` | P0 |
| Program layout / masks | `syncSceneProgramPresentation` | **Partial** (both shells) | — | — | P0 |
| Persist `sceneImages` | settings hydrate | **Working** | `settings:set` | `SetSettings` | P0 |

---

## Sources (left sidebar)

| Control | DOM / handler | Light status | Electron IPC | Go method | Pri |
| --- | --- | --- | --- | --- | --- |
| Refresh lists | `#btn-refresh-sources` | **Working** (Win32) | `capture:list-sources` | `ListCaptureSources` | P0 |
| Game Capture row / ⋯ | `#studio-source-game`, picker | **Working** / **Partial** | `capture:*`, `set-preferred` | `ListCaptureSources`, `SetPreferredCaptureSource` | P0 |
| Webcam / mic pickers | `#studio-source-webcam`, `#studio-source-mic` | **Renderer-only** (`getUserMedia`) | — | — | P0 |
| Overlay presets | `#studio-source-browser` | **Renderer-only** | — | — | P1 |
| Chat / notifications rows | `#studio-source-chat`, `#studio-source-notifications` | **Partial** (layout placeholders) | — | — | P1 |
| Browse-tab overlay capture | `getBrowseCaptureTarget` | **Stub** | `browser:*` | `GetBrowseCaptureTarget` → `nil` | N/A |
| Layer toggles | `toggleLayerForSourceKind` | **Renderer-only** | — | — | P0 |

---

## Program monitor & stats

| Control | DOM / handler | Light status | Electron IPC | Go method | Pri |
| --- | --- | --- | --- | --- | --- |
| Program video / cam / cards | `#program-*` | **Renderer-only** | — | — | P0 |
| Encode profile | `#program-quality-select` | **Working** (renderer + Go `/config` sync) | `settings:set`, relay `/config` | `SetSettings`, `BuildConfigFromSettings` | P0 |
| Dropped / FPS / latency / Mbps | `#stat-*` | **Renderer-only** (relay + WHIP) | `relay:update` | `GetRelay` | P0 |
| Platform chips | `#plat-twitch`, `#plat-youtube` | **Renderer-only** | `settings:set` | `SetSettings` | P0 |
| Recording stat | `#stat-recording` | **Renderer-only** | — | — | P0 |
| Virtual cam stat | `#stat-vcam` | **Partial** (preview) | `vcam:*` | `GetVcamCapability`, `OpenVcamOutput` | P1 |

---

## Stream controls (right sidebar)

| Control | DOM / handler | Light status | Electron IPC | Go method | Pri |
| --- | --- | --- | --- | --- | --- |
| **Go Live** | `#btn-go-live-sidebar`, wizard | **Renderer-only** + relay | `whip:publish`, `relay:*` | `PublishWhipOffer`, relay mgr | P0 |
| Go Live wizard keys | `#go-live-wizard-*` | **Renderer-only** | `settings`, addon settings | `GetSettings`, `GetAddonSettings` | P0 |
| **Start Recording** | `#btn-start-recording` | **Working** | `recording:save` | `SaveRecording` | P0 |
| Recording folder (settings) | `#btn-pick-recording-folder` | **Working** | `recording:pick-folder` | `PickRecordingFolder` | P0 |
| **Virtual camera** | `#btn-start-vcam` | **Partial** (preview compositor) | `vcam:output-open` | `OpenVcamOutput` (no driver) | P1 |
| Stream info panel | `#stream-info`, `#stream-title-text`, `#stream-category-text` | **Working** (editable title/category → `settings.json`; relay `/config` + `PublishPlatformMetadata` when live) | `settings:set`, `platform:*` | `SetSettings`, `GetPlatformViewers`, `PublishPlatformMetadata` | P0 |

---

## Audio mixer

| Control | DOM / handler | Light status | Electron IPC | Go method | Pri |
| --- | --- | --- | --- | --- | --- |
| Desktop loopback | `#audio-desktop`, meters | **Partial** (Windows WASAPI) | `window-audio:*` | `StartWindowAudio`, `onWindowAudioPcm` | P0 |
| Game-linked audio | `#audio-game` | **Partial** | same | same | P0 |
| Mic meter | `#mic-meter` | **Renderer-only** | — | — | P0 |
| Desktop output picker | `#btn-desktop-audio-settings` | **Partial** | settings | `SetSettings` | P1 |
| Game refresh gear | `#btn-game-audio-settings` | **Partial** | `window-audio:start` | `StartWindowAudio` | P0 |
| Mute channel names | label click handlers | **Renderer-only** | WHIP `replaceTrack` | — | P0 |

---

## Settings mode (`#settings-view`)

| Tab / control | Storage keys | Light status | Electron IPC | Go method | Pri |
| --- | --- | --- | --- | --- | --- |
| General: tray / lab / updates | `minimizeToTrayWhileLive`, … | **Partial** (Windows systray; `getlantern/systray`) | `settings:*`, `app:update-*` | `GetSettings`, `app_tray.go` | P1 |
| Streaming: encode / adaptive | `bitrateProfile`, `adaptiveEncode` | **Working** | `settings:set` + relay | `SetSettings` → `POST /config` | P0 |
| Streaming: title / category | `streamTitle`, `streamCategory`, `streamDescription` | **Working** (sidebar + go-live wizard; hero copy as empty-state placeholders only) | `settings:set` | `SetSettings` (`internal/settings/sanitize.go`) | P0 |
| Backup RTMP | `backupRtmpUrl/Key` + addon | **Working** (this port) | `addons:set-settings` | `SetAddonSettings` | P0 |
| Platform tokens | `twitchUserToken`, … | **Working** (persist) | `settings:set` | `SetSettings` | P1 |
| QoS export | `#btn-export-qos` | **Working** | `qos:export` | `ExportQosBundle` | P1 |
| GPU / video encoder | `#set-gpu-pref`, `#set-video-encoder` | **Working** | `settings:set` + relay | `BuildConfigFromSettings`, `ListGpuOptions` | P0 |
| Recording folder | `#set-recording-folder` | **Working** | `recording:pick-folder` | `PickRecordingFolder` | P0 |
| Replay setup / tour | `#btn-replay-*` | **Working** | `settings`, `verifySystem` | `VerifySystem` | P1 |

Full field matrix: [studio-settings-inventory.md](./studio-settings-inventory.md).

---

## Dialogs & overlays

| Surface | Light status | Electron IPC | Go method | Pri |
| --- | --- | --- | --- | --- |
| Platform keys | **Working** | `settings:set` | `SetSettings` | P0 |
| Go Live wizard | **Working** (needs healthy relay) | WHIP + relay | `PublishWhipOffer` | P0 |
| Setup wizard | **Working** | `diagnostics:verify` | `VerifySystem` | P0 |
| Onboarding tour | **Working** (no auto-start on Light) | — | — | P1 |
| Vcam help dialog | **Partial** | `vcam:get-capability` | `GetVcamCapability` | P1 |
| Marketplace | **N/A baseline** | `addons:list-marketplace` | `ListMarketplace` → `[]` | P2 |

---

## Bridge method matrix (summary)

| Bucket | Count (approx.) | MakaLight implementation | Pri |
| --- | --- | --- | --- |
| Relay + WHIP + shell + settings | ~20 | `app_relay.go`, `app_shell.go`, `app.go` | P0 |
| Capture + window audio | 4 | `internal/capture`, `internal/audio` | P0 |
| Recording + scene files | 4 | `app_recording.go` | P0 |
| Diagnostics + QoS + verify | 6 | `app_diagnostics.go`, `app_relay.go` | P0 |
| Platform metadata | 2 | `app_platform.go` | P1 |
| Updates | 4 | `app_update.go` | P1 |
| Lifecycle + tray | 2 | `app_lifecycle.go`, `app_tray.go` (`AckPrepareQuit`, systray) | P1 |
| GPU options | 1 | `app_gpu.go` | P1 |
| **Addon settings (custom RTMP)** | 2 | `app_addon_settings.go` (this port) | **P0** |
| Browser / tabs / browse capture | ~15 | `app_stubs.go` | N/A |
| Addon host / marketplace / actions | ~12 | `app_stubs.go` | P2 |
| Phone pair / WebRTC | 5 | `app_stubs.go` | P2 |
| Virtual camera device | 4 | `app_stubs.go` (preview via renderer) | P1 |
| `GetStudioPortFlags` | 1 | `app_port_flags.go` | P1 |

Electron channel names: `src/main/index.ts`. Wails binds PascalCase Go methods in `frontend/maka-bridge.js`.

---

## Sprint backlog (ordered)

### P0 — remaining after this port

| # | Item | Symptom / risk | Electron ref | Go / renderer |
| --- | --- | --- | --- | --- |
| 1 | **Relay field validation (Sky laptop)** | Chip not Ready; go-live fails | `relay.ts` cleanup/restart | `cleanup_windows.go`, `live_retry.go` |
| 2 | **Window/game audio matrix** | Silent game/desktop meters | `window-audio:*` | `internal/audio` |
| 3 | **Readme-hero program frame** | Empty/cream program monitor | renderer compositor | capture + scene layout (stream-info meta editable in sidebar) |
| 4 | **Overlay browser capture** | Search-tab overlay never starts | `browser:*` | stubs (intentional N/A) |
| 5 | **Active scene persistence** | Resets to Gameplay on launch | settings | add `activeSceneTemplateId` |
| 6 | **Virtual camera device output** | No system “Maka” cam | `virtual-camera.ts` | `vcam:*` stubs |
| 7 | **Phone pair WebRTC** | No LAN camera | `phone-pair:*` | stubs |
| 8 | **Addon host + marketplace** | No installable addons | `addon-host` | stubs (UI hidden) |

### P1

| Item | Notes |
| --- | --- |
| Cooperative quit | PR #94 — `AckPrepareQuit` |
| Minimize-to-tray while live | `app_tray.go` + `internal/tray` (Windows); close while `lifecycle=live` hides window |
| Dist CI / full `frontend/dist` in releases | `verify:makalight-dist` |
| Top bar / hero chrome | Ongoing parity slices |
| Twitch IRC / alert feed | Renderer-only |

### P2

| Item | Notes |
| --- | --- |
| Full addon runtime | [p2-addon-handoff.md](./p2-addon-handoff.md) |
| In-app browser SKU | Deprecated on baseline |

---

## Clickability / wiring fixes (this branch)

| Fix | Why |
| --- | --- |
| Onboarding overlay `pointer-events: none` | Full-screen tour captured clicks; spotlight targets (scenes, Go Live) felt dead. |
| MakaLight skips auto onboarding on studio entry | Light skips intro; auto-tour blocked the whole UI for new profiles. |
| Null-safe scene menu listeners | Partial HTML / early bundles must not throw before recording/go-live handlers register. |
| `GetAddonSettings` / `SetAddonSettings` persisted | Custom / backup RTMP for failover — was stub; go-live deps relied on empty addon state. |
| `OpenVcamOutput` returns `{ devicePath: null }` | Matches preload contract; preview compositor path works. |
| Wails systray + `beforeClose` hide while live | Ports Electron `maybeMinimizeToTray` / tray menu (`src/main/tray.ts`). |
| Stream info sidebar inputs | Title/category persist via `SetSettings` (sanitized in Go); hero strings are placeholders, not stored values. |
| Go `BuildConfigFromSettings` → relay `POST /config` | Main process mirrors `buildRelayConfigRequest`: encode profile, audio bitrates, `videoEncoderPreference`, and `gpuPreference` on relay ready + encode-related `settings:set`. |

---

## Verify

```bash
cd desktop-wails && go test ./...
npm run test:studio-wiring
node scripts/makalight-functionality-port.test.mjs
npm run makalight:bundle && npm run verify:makalight-parity
```

Sky laptop relay checklist: [makalight-port-status.md](./makalight-port-status.md) § Sky laptop relay validation.