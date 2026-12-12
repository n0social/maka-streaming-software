# Maka Studio vs Maka Studio Light — resource projections

Comparison between **Maka Studio** (full Electron flagship, v2.8.3) and **Maka Studio Light** (**MakaLight**, Wails + WebView2, v0.1.4). OBS remains the third arm in the planned study; numbers here are **Electron vs MakaLight only**.

**Important:** The [`benchmark/`](../benchmark/) harness and [`resource-utilization-analysis.md`](./resource-utilization-analysis.md) define *how* to measure; they do **not** yet publish idle/streaming medians. All runtime rows below are **labeled estimates** unless noted **measured**. Replace this table when `benchmark/runs/**/metrics.csv` is populated on Windows.

Canonical machine-readable data: [`benchmark/projections.json`](../benchmark/projections.json).  
Regenerate charts: `node scripts/generate-resource-projection-charts.mjs` (SVG under `docs/paper/figures/`; PNG if Python `matplotlib` is available).

## Process model (what we count)

| Stack | Typical roots summed for private bytes |
| --- | --- |
| Maka Electron | `Maka.exe` + Chromium children (GPU, utility, renderer×n) + Node **open relay** when live |
| MakaLight | `MakaLight.exe` (Go) + `msedgewebview2.exe` + Node relay when live |

Both stacks reuse the same HTML studio and WHIP → **relay/** → RTMP path ([`wails-migration-plan.md`](./wails-migration-plan.md)). MakaLight does **not** ship a second Chromium; Electron does.

## Projection table

Ranges are **low – mid – high** (conservative). Mid is used for the session cost index.

| Metric | Maka Electron | MakaLight | Kind |
| --- | --- | --- | --- |
| Installer download | **100.1 MB** | **48.8 MB** | **Measured** [^3][^4] |
| Installed on disk | 320 – **390** – 480 MB | 110 – **145** – 190 MB | Estimate [^5] |
| Idle RAM (private bytes, tree) | 420 – **560** – 720 MB | 260 – **340** – 450 MB | Estimate [^1][^6] |
| Active stream RAM | 580 – **760** – 980 MB | 420 – **540** – 700 MB | Estimate |
| Idle CPU (% of 8-logical-core box) | 2.5 – **4.5** – 7.0% | 1.5 – **3.0** – 5.5% | Estimate |
| Streaming CPU (avg) | 14 – **22** – 32% | 12 – **19** – 28% | Estimate |
| Cold start → first studio frame | 5 – **7.5** – 11 s | 2.5 – **4.0** – 6.5 s | Estimate |
| Child / helper processes | 5 – **8** – 12 | 1 – **2** – 4 | Estimate [^2] |
| GPU VRAM while streaming | 160 – **260** – 420 MB | 130 – **210** – 360 MB | Estimate |

**Measured installer sources:** GitHub release assets `Maka-Setup-2.8.3.exe` (105 016 223 bytes) and `MakaLight-amd64-installer.exe` (51 186 240 bytes).

## Session cost index (relative, not dollars)

While **streaming** at 1080p60 with hardware encoder, a weighted index sets **Maka Electron = 100**:

- 45% streaming RAM median  
- 45% streaming CPU median  
- 10% installer download size  

| Duration | Maka Electron | MakaLight (mid) | MakaLight range |
| --- | ---: | ---: | ---: |
| 1 h | 100 | **76** | 68 – 84 |
| 4 h | 100 | **76** | 68 – 84 |
| 8 h | 100 | **76** | 68 – 84 |

Long-session index is flat because RAM and CPU averages dominate; thermal throttling and game capture load are not modeled. When real CSV medians exist, recompute index from measured streaming state only.

## Methodology & assumptions

1. **Private bytes, not working set** — sum process-tree private bytes (see benchmark README) so shared WebView2 DLLs are not double-counted naïvely in working set.
2. **Same scene** — preview visible, not streaming (idle); sustained RTMP (streaming); future in-game arm matches OBS study in `resource-utilization-analysis.md`.
3. **Electron overhead** — bundled Chromium multi-process model vs one WebView2 renderer ([^5]); encode still runs in the browser engine on both stacks, so CPU/GPU savings are **partial**, not “native OBS class.”
4. **Relay parity** — both spawn Node `relay/src/index.mjs`; relay RAM (~80–150 MB estimate) appears in streaming rows for both.
5. **Wails marketing figures** — idle “30–50 MB” shell claims are **not** used; full studio + WebView2 DOM is much larger ([^6]).

## Next step: replace estimates

```bash
# When Windows sampling lands in benchmark/record.mjs:
node benchmark/record.mjs --stack electron --state idle --label run01 --duration 600
node benchmark/record.mjs --stack makalight --state streaming --label run01 --duration 600
node scripts/plot-benchmark.mjs   # future: aggregate medians into projections.json
```

## Footnotes

[^1]: [`docs/resource-utilization-analysis.md`](./resource-utilization-analysis.md) — architecture and measurement plan; explicitly no collected idle numbers yet.  
[^2]: [`benchmark/README.md`](../benchmark/README.md) — process roots and CSV schema.  
[^3]: [GitHub release v2.8.3](https://github.com/n0social/maka-streaming-software/releases/tag/v2.8.3) installer asset size.  
[^4]: [GitHub release makalight-v0.1.4](https://github.com/n0social/maka-streaming-software/releases/tag/makalight-v0.1.4) installer asset size.  
[^5]: [`docs/wails-migration-plan.md`](./wails-migration-plan.md) — BrowserWindow + Chromium vs Wails + WebView2.  
[^6]: [`docs/resource-utilization-analysis.md`](./resource-utilization-analysis.md) — disclaimer on Wails vendor idle RAM claims.