# Maka Studio — lightweight video game streaming platform

**Official v2.8.3 — cloud streaming for streamers on Windows.** Maka is free streaming software built for **cloud gamers** and **PVP / competitive live streams**: capture play from **NVIDIA GeForce NOW**, **Xbox Cloud Gaming**, **Shadow PC**, and **Cloud Moon**, then go live to **Twitch**, **YouTube**, or custom RTMP with the bundled open **MAKA.relay** — less overhead than wiring up a full OBS stack first.

**Site:** [makalive.stream](https://makalive.stream) · **Download (flagship):** [MakaLight 0.1.4](https://makalive.stream/download.html) · **Legacy Electron:** [v2.8.3](https://github.com/n0social/maka-streaming-software/releases/tag/v2.8.3)


![Maka studio with a live game stream in the program monitor](docs/readme-hero.png)

Maka is **free streaming software** for Windows: a desktop **Electron studio** for game capture, scenes, and **Go Live** without wiring up OBS first. A local **open MAKA.relay** (`relay/`, port **38473**) takes WHIP from the app, encodes with FFmpeg, and pushes **RTMP** to Twitch, YouTube, or custom ingest. Stream keys stay in relay RAM — not written to disk by the UI.

**Website:** [makalive.stream](https://makalive.stream)

---

## Get MakaLight (0.1.4 — flagship)

The current **MakaLight** Windows installer is **[makalight-v0.1.4](https://github.com/n0social/maka-streaming-software/releases/tag/makalight-v0.1.4)**:

- **[MakaLight-amd64-installer.exe](https://github.com/n0social/maka-streaming-software/releases/download/makalight-v0.1.4/MakaLight-amd64-installer.exe)** (NSIS — registers in Settings → Apps)
- Landing page: **[makalive.stream/download.html](https://makalive.stream/download.html)**

See [desktop-wails/README.md](desktop-wails/README.md) and [docs/makalight-release.md](docs/makalight-release.md).

## Get Maka Electron (v2.8.3 — legacy benchmark)

The frozen Electron Windows installer is **[v2.8.3](https://github.com/n0social/maka-streaming-software/releases/tag/v2.8.3)** (`Maka-Setup-2.8.3.exe`, app version **2.8.3**). It bundles **open MAKA.relay 0.1.1** (no separate relay download). The addon marketplace stays out of this build.

`git checkout v2.8.3` matches the published build.

### Recent updates

**0.2.8**

- Studio preload is **`window.maka`**. Addon pages load from **`maka-addon://`**, manifests are **`maka-addon.json`**, and catalog ids are **`com.maka.*`**. The encoder binary we ship is **`MAKArelay.exe`**. The app still starts an encoder that was unpacked under the previous folder name, and it still sets the process environment that v0.1.0 reads.

**0.2.5**

- The encoder is **MAKA.relay** (`MAKArelay.exe`); the app looks in `%LOCALAPPDATA%\MAKArelay` first and still reads the older encoder folder because the current binary extracts there.
- The site is [https://makalive.stream](https://makalive.stream); the marketing site hero is the MAKA wordmark.

### Option A — Download (Windows)

1. Download **[Maka-Setup-2.8.3.exe](https://github.com/n0social/maka-streaming-software/releases/download/v2.8.3/Maka-Setup-2.8.3.exe)** from the [v2.8.3 release](https://github.com/n0social/maka-streaming-software/releases/tag/v2.8.3).
2. Run the installer on **Windows 10 or 11** (x64).
3. **Windows SmartScreen** may warn because the build is **unsigned** — that is expected until code signing is in place.

### Option B — Build from source (`main`)

```bash
git clone https://github.com/n0social/maka-streaming-software.git
cd maka-streaming-software
git checkout main
npm install
npm run prepare:relay
npm run dev
```

On Windows, `npm run dist` produces the NSIS installer. Use tag **`v2.8.3`** if you need a tree that exactly matches the published installer above.

### Browser pipeline test

To exercise **WHIP → localhost relay** in Chrome, see **[docs/web-relay.md](docs/web-relay.md)**:

```bash
npm run dev:web-studio   # open relay :38473 + static site :8765 → /stream/
```

Production preview: [makalive.stream/stream/](https://makalive.stream/stream/).

---

## What it does

| Piece | Role |
|--------|------|
| **Studio** | Program monitor, display/window capture, webcam/mic, layers, destinations, Go Live |
| **Browse** | Multi-tab Chromium pane (Twitch, YouTube Studio, chat) with optional chat pop-out |
| **MAKA.relay** | Open encoder (`relay/`) on port **38473** — WHIP in, RTMP out to your platforms |

---

## Phone camera & mic

In **v0.2.4** (and on `main`): optional add-on — pair your phone via **QR code**, use the phone as an independent camera and/or mic, **60s rejoin** if the connection drops, with **STUN** and optional **TURN**.

---

## Live stream recovery (v0.2.4)

Automatic reconnect with a **fatal-vs-blip** retry policy (ingest/key errors stop immediately; network blips retry longer), a **WHIP outbound video stall** watchdog, and optional **backup RTMP ingest** failover when primary ingest fails.

---

## Requirements

| | Download | Source build |
|---|----------|--------------|
| **OS** | Windows 10/11 (x64) | Windows 10/11 recommended for `npm run dist` |
| **Node.js** | Not required | **Node 22+** |
| **Relay** | Bundled in installer (`relay/`) | `npm run prepare:relay` then `npm run dev` |

---

## Architecture

```
[Display / window / webcam / mic / optional phone]
        │  capture APIs
        ▼
[Maka Studio UI]  ──WHIP──►  [MAKA.relay :38473]  ──RTMP──►  Twitch / YouTube / Custom
[Browse tabs / chat]
```

---

## Scripts

| Script | Purpose |
|--------|---------|
| `npm run dev` | Electron + Vite dev |
| `npm run build` | Production build to `out/` |
| `npm run preview` | Run built app |
| `npm run relay:open` | Run open MAKA.relay on :38473 |
| `npm run prepare:relay` | Install relay `node_modules` before `dist` |
| `npm run verify` | Offline verification |
| `npm run dist` | Windows installer via electron-builder |
| `npm run dist:signed` | Signed release (needs `CSC_LINK` — see [docs/CODE-SIGNING.md](./docs/CODE-SIGNING.md)) |
| `npm run release:manifest` | Update `site/browser-manifest.json` from latest build |

## Privacy & safety

- Keys are not written to disk by the browser UI (relay RAM only).
- **Demo mode** (Settings) skips stream-key format checks — useful for walkthroughs and testing without real keys.
- **Browse stays on streaming sites** — the built-in browser can't open Maka download or project pages (keeps you on Twitch, YouTube, and chat).

---

## SmartScreen & trust

The v2.8.3 installer is **unsigned**. SmartScreen may block or warn on first run. Only download from the official GitHub release linked above.

---

## License

MIT — see [LICENSE](./LICENSE).

---

## Repository

`https://github.com/n0social/maka-streaming-software`

---

## Support

<p align="center">
  <a href="https://donate.stripe.com/cNi5kE6F7e3xg3EfOagMw00">
    <img src="docs/buy-me-a-coffee.png" alt="Buy Me a Coffee" width="217" />
  </a>
</p>
