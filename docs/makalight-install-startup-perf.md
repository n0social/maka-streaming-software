# Maka Studio Light — install & cold start performance

Notes for **0.1.6+**, including Surface Book (1st gen) reports (~30–35 s install, multi‑minute first window).

## Root causes (ranked)

| # | Area | Impact | Notes |
|---|------|--------|--------|
| 1 | **Hardware + Defender** | First launch minutes | WebView2 Evergreen bootstrap, real‑time scan of thousands of extracted `relay/node_modules` files on first run. Not fixable in app code alone. |
| 2 | **Install extract count** | ~30–45 s on slow disks | Staged tree is **~2.5k+ files** in `relay/node_modules` plus `window-audio/`, `node.exe`, and the app. NSIS LZMA **solid** (Wails default) trades smaller download for CPU‑heavy decompress. |
| 3 | **Pre‑0.1.6 junction bloat** | Multi‑minute installs | `relay/node_modules/maka` junction pulled the whole monorepo into the installer (see release 0.1.6 notes). Fixed in 0.1.6 staging filters. |
| 4 | **Embedded studio UI** | WebView parse cost | `go:embed` of `frontend/dist` (~8 MiB, **~260 files**, **~7.4 MiB** game thumbnails). Window chrome can appear before relay is ready; embed size affects WebView2 first paint. |
| 5 | **Relay auto‑start** | Chip “starting”, not blank window | Node sidecar + up to ~20 s health poll. Runs **off the UI thread**; should not block `wails.Run` showing the window. |
| 6 | **Startup update check** | Background CPU/network | Was **12 s** sleep before GitHub release check; now **4 s** and always async. |

## Install (NSIS)

### Expected baselines

| Machine | ~Files | ~Payload | Typical install |
|---------|--------|----------|-----------------|
| NVMe desktop | 2.5k+ | ~50 MiB compressed / ~120+ MiB extracted | 8–15 s |
| Surface Book 1 (HDD class) | same | same | **25–45 s** (Sky’s ~30–35 s is normal) |
| Broken pre‑0.1.6 junction | 10k+ | hundreds of MiB | minutes |

Audit a staged tree (Windows or after `makalight-stage`):

```bash
node scripts/makalight-stage-audit.mjs desktop-wails/build/bin
```

### Packaging pipeline

1. `wails build` → `MakaLight.exe` + first-pass NSIS (no relay).
2. `makalight-stage.mjs` → `relay/`, `node/node.exe`, `window-audio/`.
3. `makalight-nsis.mjs` → patch `project.nsi`, optional compressor, rebuild installer.

### Faster compression (optional, 0.1.7 candidate)

Set on the **build host** before `makalight-nsis.mjs`:

```text
MAKA_NSIS_FAST_COMPRESS=1
```

Uses `SetCompressor /FINAL zlib` — faster install on weak CPUs, installer ~5–15% larger. Default remains Wails LZMA until product review.

### What we do **not** strip (risk)

- Relay `node_modules` runtime deps (werift, ffmpeg bindings, etc.)
- WebView2 bootstrapper (Wails NSIS section)

## Cold start (Wails)

### Sequence vs Electron

| Step | Electron Maka | Maka Studio Light |
|------|---------------|-------------------|
| Runtime | Chromium bundled in process | **WebView2** (OS component; first run can be slow) |
| Window | `createMainWindow()` in `app.whenReady` | Wails shows window when WebView2 + embed FS ready |
| Relay | `void relay.start()` (non-blocking) | `go autoStartRelay()` → `StartRelay()` in background |
| Intro | Electron intro until Stream | **Auto-skipped** when `window.go.main.App` present |
| Updates | `initAutoUpdate` (settings-gated) | `autoCheckUpdatesOnStartup` after **4 s** (packaged only) |

### Instrumentation (support / Sky)

```text
set MAKALIGHT_STARTUP_LOG=1
```

Launch Maka Studio Light from that shell. Phases go to stderr and:

```text
%AppData%\Maka\logs\startup.log
```

Markers include: `main.begin`, `new_app.done`, `startup.begin`, `dom_ready`, `relay.autostart.begin/done`, `update.autocheck.begin`.

### Code-side wins in this branch

- **`OnDomReady` + `startuplog`** — measure WebView readiness vs relay.
- **Relay auto-start** — nested goroutine; subscribe delay **150 ms** (was 300 ms); never blocks `OnStartup`.
- **Update check delay** — **4 s** (was 12 s); still off when `autoCheckUpdatesOnStartup` is false.

### Hardware-limited (no code fix)

- First WebView2 runtime init on old Intel iGPU / low RAM.
- Windows Defender scanning `Program Files\…\MakaLight\relay\node_modules` on first execution.
- HDD random I/O during install extract.

## Surface Book gen 1 checklist

After **0.1.6** installer (junction fix):

1. Install time ~30–40 s → **expected** unless Defender throttles NSIS.
2. First window slow → set `MAKALIGHT_STARTUP_LOG=1`, capture `startup.log`, note `dom_ready` vs `relay.autostart.done`.
3. Confirm install folder contains `relay\`, `node\node.exe`, `window-audio\` beside `MakaLight.exe`.
4. Second launch should be much faster (WebView2 + AV caches warm).

Propose **0.1.7** after review: enable `MAKA_NSIS_FAST_COMPRESS=1` in release workflow if install time still high on Sky’s machine.