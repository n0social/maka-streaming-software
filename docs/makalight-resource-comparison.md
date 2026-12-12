# Maka Studio vs Maka Studio Light vs OBS — resource projections

Three-way comparison among **Maka Studio** (full Electron flagship, v2.8.3), **Maka Studio Light** (**MakaLight**, Wails + WebView2, v0.1.4), and **OBS Studio** (native C/C++, v33.0.3). Runtime numbers for Maka stacks are **engineering estimates** until Windows `benchmark/record.mjs` sampling lands. **OBS runtime rows are third-party estimates** synthesized from cited community benchmarks (not primary Maka measurements).

**Important:** The [`benchmark/`](../benchmark/) harness defines *how* to measure; it does **not** yet publish idle/streaming medians for any stack. Replace this table when `benchmark/runs/**/metrics.csv` is populated on Windows.

Canonical machine-readable data: [`benchmark/projections.json`](../benchmark/projections.json).  
Regenerate charts: `npm run plot:projections` (add `-- --artifacts` to mirror PNGs into review artifacts).  
Interactive gallery (local): [`docs/paper/figures/makalight-resource-dashboard.html`](./paper/figures/makalight-resource-dashboard.html).

## Fair comparison assumptions

Aligned with [`resource-utilization-analysis.md`](./resource-utilization-analysis.md):

| Parameter | Value |
| --- | --- |
| Resolution / fps | **1080p60** (1920×1080) |
| Video bitrate | **6000 kbps** CBR (typical Twitch-class) |
| Encoder | **Hardware** (NVENC or equivalent) for streaming CPU/RAM rows |
| Idle state | Preview visible, **not** streaming |
| Streaming state | Sustained **RTMP** encode + push |

Maka stacks use WHIP in the browser engine → Node **`relay/`** → RTMP. OBS composites and encodes in **`obs64.exe`** with **no** bundled Chromium and **no** separate Node relay ([^13]).

## Process model (what we count)

| Stack | Typical roots summed for private bytes |
| --- | --- |
| Maka Electron | `Maka.exe` + Chromium children (GPU, utility, renderer×n) + Node **open relay** when live |
| MakaLight | `MakaLight.exe` (Go) + `msedgewebview2.exe` + Node relay when live |
| OBS Studio | `obs64.exe` (+ in-process plugin DLLs; not a multi-process browser tree) |

Both Maka stacks reuse the same HTML studio and WHIP → **relay/** → RTMP path ([`wails-migration-plan.md`](./wails-migration-plan.md)). MakaLight does **not** ship a second Chromium; Electron does. OBS is a single native compositor/encoder.

## Projection table

Ranges are **low – mid – high** (conservative). Mid values feed the session cost index.

| Metric | Maka Electron | MakaLight | OBS Studio | Kind |
| --- | --- | --- | --- | --- |
| Installer download | **100.1 MB** | **48.8 MB** | **184.8 MB** | Maka **measured** [^3][^4]; OBS **measured** [^7] |
| Installed on disk | 320 – **390** – 480 MB | 110 – **145** – 190 MB | 300 – **400** – 520 MB | Estimate (OBS third-party) |
| Idle RAM (private bytes, tree) | 420 – **560** – 720 MB | 260 – **340** – 450 MB | 200 – **300** – 450 MB | Estimate (OBS third-party [^8][^9]) |
| Active stream RAM | 580 – **760** – 980 MB | 420 – **540** – 700 MB | 400 – **520** – 720 MB | Estimate (OBS third-party [^10]) |
| Idle CPU (% of 8-logical-core box) | 2.5 – **4.5** – 7.0% | 1.5 – **3.0** – 5.5% | 0.8 – **1.5** – 3.0% | Estimate (OBS third-party [^8][^9]) |
| Streaming CPU (avg) | 14 – **22** – 32% | 12 – **19** – 28% | 6 – **10** – 16% | Estimate (OBS third-party [^11]) |
| Cold start → first frame | 5 – **7.5** – 11 s | 2.5 – **4.0** – 6.5 s | 1.5 – **2.5** – 4.0 s | Estimate (OBS third-party [^10]) |
| Child / helper processes | 5 – **8** – 12 | 1 – **2** – 4 | 1 – **1** – 2 | Estimate |
| GPU VRAM while streaming | 160 – **260** – 420 MB | 130 – **210** – 360 MB | 100 – **180** – 300 MB | Estimate (OBS third-party) |

**Measured installer sources:** GitHub `Maka-Setup-2.8.3.exe` (105 016 223 bytes), `MakaLight-amd64-installer.exe` (51 186 240 bytes), and [OBS Studio 33.0.3](https://github.com/obsproject/obs-studio/releases/tag/33.0.3) Windows x64 installer (184.8 MB per release asset table).

## OBS architecture (why RAM/CPU differ)

- **Native C/C++** application from [obsproject/obs-studio](https://github.com/obsproject/obs-studio); **no** embedded Chromium or Electron shell [^13].
- Capture, compositing, and RTMP output run in one primary process; plugins load in-process rather than spawning a browser farm.
- **Third-party idle RAM** with a simple scene often lands near **200–300 MB** on Windows (Task Manager) [^8][^9], versus **hundreds of MB to ~1 GB+** when browser sources, plugins, or media buffers pile up (common in long-lived configs).
- **Third-party streaming CPU** at 1080p60 with **NVENC** is often quoted around **~5–10%** total CPU on modern 8-thread boxes [^11], below Maka’s browser + relay stack because Maka still pays for Chromium/WebView2 + WHIP + FFmpeg relay.

PC Watch’s older NVENC study [^12] reports **incremental** CPU (+4–21%) when adding OBS on top of a heavy game capture; our streaming CPU row is **app-only average**, not in-game delta.

## Session cost index (relative, not dollars)

While **streaming** at 1080p60 with a hardware encoder, a weighted index sets **Maka Electron = 100**:

- 45% streaming RAM median  
- 45% streaming CPU median  
- 10% installer download size  

| Product | Mid index | Range (low – high) |
| --- | ---: | ---: |
| Maka Electron | **100** | 100 |
| MakaLight | **76** | 68 – 84 |
| OBS Studio | **70** | 58 – 88 |

OBS can beat Electron on RAM/CPU medians but loses on **installer weight** (184.8 MB download vs 100.1 MB Maka). MakaLight sits between: much smaller installer than either, but still carries WebView2 + relay at stream time.

Long-session index is flat across 1 h / 4 h / 8 h because averages dominate; thermal throttling and game capture are not modeled.

## Charts

![RAM and CPU three-way projections](./paper/figures/maka-resource-ram-cpu.png)

![Footprint three-way projections](./paper/figures/maka-resource-footprint.png)

![Session cost index](./paper/figures/maka-resource-session-index.png)

## Methodology & assumptions

1. **Private bytes, not working set** — sum process-tree private bytes (see benchmark README) so shared WebView2 DLLs are not double-counted naïvely in working set.
2. **Same scene intent** — preview visible, not streaming (idle); sustained RTMP (streaming); future in-game arm matches [`resource-utilization-analysis.md`](./resource-utilization-analysis.md).
3. **Electron / WebView2 overhead** — bundled Chromium multi-process model vs one WebView2 renderer ([^5]); encode still runs in the browser engine on both Maka stacks, so CPU/GPU savings vs OBS are **partial**, not automatic parity with native OBS.
4. **Relay parity (Maka only)** — Electron and MakaLight spawn Node `relay/src/index.mjs`; relay RAM (~80–150 MB estimate) appears in Maka streaming rows. OBS has **no** equivalent hop.
5. **OBS labeling** — every OBS runtime cell above is a **third-party estimate** unless the installer row (GitHub asset size). Do not treat forum/blog numbers as Maka-validated benchmarks.
6. **Wails marketing figures** — idle “30–50 MB” shell claims are **not** used; full studio + WebView2 DOM is much larger ([^6]).

## Next step: replace estimates with CSV medians

```bash
node benchmark/record.mjs --stack electron --state idle --label run01 --duration 600
node benchmark/record.mjs --stack makalight --state streaming --label run01 --duration 600
node benchmark/record.mjs --stack obs --state streaming --label run01 --duration 600
node scripts/plot-benchmark.mjs   # future: aggregate medians into projections.json
npm run plot:projections
```

## Footnotes & sources

[^1]: [`docs/resource-utilization-analysis.md`](./resource-utilization-analysis.md) — architecture and measurement plan.  
[^2]: [`benchmark/README.md`](../benchmark/README.md) — process roots and CSV schema.  
[^3]: [GitHub release v2.8.3](https://github.com/n0social/maka-streaming-software/releases/tag/v2.8.3) installer asset size.  
[^4]: [GitHub release makalight-v0.1.4](https://github.com/n0social/maka-streaming-software/releases/tag/makalight-v0.1.4) installer asset size.  
[^5]: [`docs/wails-migration-plan.md`](./wails-migration-plan.md) — BrowserWindow + Chromium vs Wails + WebView2.  
[^6]: [`docs/resource-utilization-analysis.md`](./resource-utilization-analysis.md) — disclaimer on Wails vendor idle RAM claims.  
[^7]: [OBS Studio 33.0.3 release](https://github.com/obsproject/obs-studio/releases/tag/33.0.3) — `OBS-Studio-33.0.3-Windows-x64-Installer.exe` **184.8 MB** (official asset).  
[^8]: Third-party estimate — [OBS セーフモード vs 通常起動 RAM/CPU](https://thats-it.co.jp/2024/03/27/obs-datesize/) (empty scene ~203–297 MB RAM, 2024).  
[^9]: Third-party estimate — [OBS Forums: blank scene collection](https://obsproject.com/forum/threads/obs-eats-a-ton-of-resources-any-way-to-tell-which-plugins-take-them-up.164069/) (~214–220 MB with preview).  
[^10]: Third-party estimate — [OBS vs Streamlabs RAM/CPU table](https://www.screensnap.pro/blog/obs-vs-streamlabs) (idle ~320 MB, streaming ~510 MB, NVENC 1080p60 6 Mbps, Ryzen 7 5800X / RTX 3070).  
[^11]: Third-party estimate — [OBS vs Streamlabs CPU test](https://laptopjudge.com/obs-studio-vs-streamlabs-desktop/) (~9% CPU NVENC 1080p60 6000 CBR).  
[^12]: Third-party estimate — [PC Watch OBS NVENC game streaming](https://pc.watch.impress.co.jp/docs/column/kikidokoro/1290175.html) (+4–21% incremental CPU, 1080p60).  
[^13]: [OBS Project](https://obsproject.com/) / [obs-studio source](https://github.com/obsproject/obs-studio) — native application, no bundled Chromium.