# Debug — Step 2: Window game audio

**Electron:** `window-audio:start`, `window-audio:stop`, event `window-audio:pcm` via `loopback-capture` ([`window-process-audio.ts`](../src/main/window-process-audio.ts)).

**MakaLight:** `StartWindowAudio`, `StopWindowAudio`, `EventsEmit("window-audio:pcm")` via [`internal/audio`](../desktop-wails/internal/audio/window.go) + [`window-audio-worker.mjs`](../desktop-wails/scripts/window-audio-worker.mjs).

Packaged installs stage `window-audio/` beside `MakaLight.exe` (worker + `loopback-capture` native module). Linux CI and dev VMs **cannot** hear games — game audio is Windows-only; tests assert the same failure JSON as Electron.

**Windows hardware sign-off:** use the full matrix in [makalight-window-audio-windows-test-matrix.md](./makalight-window-audio-windows-test-matrix.md) (rows W1–W12).

## Automated

```bash
cd desktop-wails && go test ./internal/audio/... -v
npm run test:makalight-window-audio   # staging layout
npm run test:window-audio             # wrapper for Go tests
```

On Linux: `Start` returns `{ ok: false, message: "Game audio follows a window on Windows." }`.

## Windows validation (real game / app audio)

Prerequisites:

1. `npm ci` (installs root `loopback-capture`).
2. For **dev**: `export MAKA_REPO_ROOT=/path/to/repo` if the worker is not found from cwd.
3. For **installer / staged build**: run `node scripts/makalight-stage.mjs desktop-wails/build/bin` after `wails build` — confirms `build/bin/window-audio/` exists.

### Studio (recommended)

```bash
npm run makalight:bundle
cd desktop-wails
wails dev
```

1. Pick a **window** source (not full screen).
2. Play audio in that window (game, browser tab, VLC, etc.).
3. Game audio meter should move; desktop audio meter reflects full playback device.
4. Switch to a **screen** source → game audio stops (`stopWindowAudio`); only desktop meter remains.
5. Switch back to the window → new `session` in `startWindowAudio` response; meter resumes.
6. Click game-audio gear (refresh) → same window re-binds without error toast.

### Worker alone (PID sanity)

```powershell
# Task Manager → Details → note PID of a process playing audio
$env:NODE_PATH = "C:\path\to\repo\node_modules"
node desktop-wails\scripts\window-audio-worker.mjs <pid> 2>err.txt | Select-Object -First 1
Get-Content err.txt   # expect WINDOW_AUDIO_READY
```

Binary stdout is framed PCM (`uint32le` length + bytes). Exit code `2` = `loopback-capture` missing; `3` = capture start failed (stderr `WINDOW_AUDIO_ERROR …`).

### Packaged / CI-shaped layout

After `makalight-stage.mjs`:

```text
build/bin/
  MakaLight.exe
  node/node.exe
  relay/...
  window-audio/window-audio-worker.mjs
  window-audio/node_modules/loopback-capture/...
```

Run `MakaLight.exe` from `build/bin` (not from `desktop-wails/`). `VerifySystem` does not gate game audio, but missing `window-audio/` causes start failure: *Window audio capture is unavailable in this build.*

## Pass criteria

- Failure messages match Electron [`window-process-audio.ts`](../src/main/window-process-audio.ts) (also locked in Go tests).
- `{ ok: true, session: N }` increments on each successful start.
- Worker emits `WINDOW_AUDIO_READY` before PCM; Go waits before returning `ok: true` (start errors surface to the renderer).
- PCM events include matching `session`; stale sessions ignored in renderer (`maka-bridge.js` decodes base64/array `pcm`).
- NSIS bundle includes `File /r "..\..\bin\window-audio"` after `makalight-nsis.mjs`.
- Worker handles stdout backpressure / `EPIPE` and exits cleanly when the Go parent stops (no zombie `node.exe` after `StopWindowAudio` or app quit).
