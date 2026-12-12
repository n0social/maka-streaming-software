#!/usr/bin/env node
/**
 * Render benchmark/projections.json to SVG (+ PNG when matplotlib is available).
 * Usage: node scripts/generate-resource-projection-charts.mjs [--out dir]
 */
import { mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import { dirname, join, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import { spawnSync } from 'node:child_process'

const __dirname = dirname(fileURLToPath(import.meta.url))
const root = join(__dirname, '..')
const data = JSON.parse(readFileSync(join(root, 'benchmark', 'projections.json'), 'utf8'))

const outArg = process.argv.indexOf('--out')
const outDir = resolve(outArg >= 0 && process.argv[outArg + 1] ? process.argv[outArg + 1] : join(root, 'docs', 'paper', 'figures'))
mkdirSync(outDir, { recursive: true })

const colors = { electron: '#4f6ef7', makalight: '#2da87a' }

function rangeBarSvg({ title, subtitle, items, width = 920, rowH = 52, pad = { t: 56, r: 24, b: 32, l: 220 } }) {
  const n = items.length
  const height = pad.t + pad.b + n * rowH
  const plotW = width - pad.l - pad.r
  const maxHigh = Math.max(...items.flatMap((m) => [m.electron.high, m.makalight.high]))
  const scale = (v) => pad.l + (v / maxHigh) * plotW

  let body = ''
  items.forEach((m, i) => {
    const y = pad.t + i * rowH + 8
    const label = m.name + (m.kind === 'measured' ? ' [measured]' : ' [est.]')
    body += `<text x="${pad.l - 8}" y="${y + 14}" text-anchor="end" font-size="12" fill="#333">${escapeXml(label)}</text>\n`
    for (const [key, col] of [
      ['electron', colors.electron],
      ['makalight', colors.makalight],
    ]) {
      const r = m[key]
      const yb = y + (key === 'electron' ? 0 : 18)
      const x1 = scale(r.low)
      const x2 = scale(r.high)
      const xm = scale(r.mid)
      body += `<line x1="${x1}" y1="${yb + 6}" x2="${x2}" y2="${yb + 6}" stroke="${col}" stroke-width="6" stroke-linecap="round"/>\n`
      body += `<circle cx="${xm}" cy="${yb + 6}" r="4" fill="${col}"/>\n`
    }
  })

  const legend = `
    <rect x="${pad.l}" y="16" width="12" height="12" fill="${colors.electron}"/><text x="${pad.l + 18}" y="26" font-size="11">Maka Studio (Electron)</text>
    <rect x="${pad.l + 200}" y="16" width="12" height="12" fill="${colors.makalight}"/><text x="${pad.l + 218}" y="26" font-size="11">MakaLight (Wails)</text>
  `

  return `<?xml version="1.0" encoding="UTF-8"?>
<svg xmlns="http://www.w3.org/2000/svg" width="${width}" height="${height}" viewBox="0 0 ${width} ${height}">
  <rect width="100%" height="100%" fill="#fafafa"/>
  <text x="${pad.l}" y="40" font-size="16" font-weight="600" fill="#111">${escapeXml(title)}</text>
  <text x="${pad.l}" y="${height - 10}" font-size="10" fill="#666">${escapeXml(subtitle)}</text>
  ${legend}
  ${body}
</svg>`
}

function escapeXml(s) {
  return String(s).replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/"/g, '&quot;')
}

const ramCpuItems = data.metrics.filter((m) =>
  ['idle_ram_mb', 'streaming_ram_mb', 'idle_cpu_pct', 'streaming_cpu_pct'].includes(m.id),
)
const footprintItems = data.metrics.filter((m) =>
  ['installer_download_mb', 'installed_disk_mb', 'cold_start_s', 'child_process_count', 'gpu_vram_mb'].includes(m.id),
)

const ramSvg = rangeBarSvg({
  title: 'RAM & CPU projections (conservative ranges)',
  subtitle: 'Bar = low–high; dot = mid. Sources: benchmark/projections.json — estimates until makabench CSV exists.',
  items: ramCpuItems,
})
const footSvg = rangeBarSvg({
  title: 'Distribution & runtime footprint projections',
  subtitle: 'Installer sizes measured from GitHub releases v2.8.3 and makalight-v0.1.4.',
  items: footprintItems,
})

writeFileSync(join(outDir, 'maka-resource-ram-cpu.svg'), ramSvg)
writeFileSync(join(outDir, 'maka-resource-footprint.svg'), footSvg)

// Session cost simple bar chart
const idx = data.sessionCostIndex
const w = 480
const h = 220
const barMaxH = 100
const baseY = 180
const sessionSvg = `<?xml version="1.0" encoding="UTF-8"?>
<svg xmlns="http://www.w3.org/2000/svg" width="${w}" height="${h}">
  <rect width="100%" height="100%" fill="#fafafa"/>
  <text x="20" y="28" font-size="14" font-weight="600">Streaming session cost index (relative)</text>
  <text x="20" y="48" font-size="10" fill="#555">${escapeXml(idx.description)}</text>
  <rect x="80" y="${baseY - barMaxH}" width="120" height="${barMaxH}" fill="${colors.electron}"/>
  <text x="140" y="72" text-anchor="middle" font-size="11">Electron = 100</text>
  <rect x="260" y="${baseY - (idx.makalightIndex.mid / 100) * barMaxH}" width="120" height="${(idx.makalightIndex.mid / 100) * barMaxH}" fill="${colors.makalight}"/>
  <text x="320" y="72" text-anchor="middle" font-size="11">MakaLight ~${idx.makalightIndex.mid}</text>
  <text x="20" y="${h - 12}" font-size="9" fill="#666">Flat across ${idx.sessionsHours.join('h / ')}h — RAM+CPU weighted; not dollar cost.</text>
</svg>`
writeFileSync(join(outDir, 'maka-resource-session-index.svg'), sessionSvg)

// Optional PNG via python matplotlib one-shot
const py = `import json, matplotlib
matplotlib.use('Agg')
import matplotlib.pyplot as plt
from pathlib import Path
out = Path(${JSON.stringify(outDir)})
data = json.loads(Path(${JSON.stringify(join(root, 'benchmark', 'projections.json'))}).read_text())
colors = {'electron': '#4f6ef7', 'makalight': '#2da87a'}

def plot_group(metrics, fname, title):
    names = [m['name'] + (' *' if m['kind']=='measured' else '') for m in metrics]
    y = range(len(names))
    fig, ax = plt.subplots(figsize=(10, max(3, len(names)*0.55)))
    for i, m in enumerate(metrics):
        for j, key in enumerate(['electron', 'makalight']):
            r = m[key]
            offs = 0.12 if key == 'electron' else -0.12
            ax.hlines(i+offs, r['low'], r['high'], colors=colors[key], linewidth=5)
            ax.plot(r['mid'], i+offs, 'o', color=colors[key], markersize=6)
    ax.set_yticks(list(y))
    ax.set_yticklabels(names)
    ax.set_xlabel('Value (mixed units — see makalight-resource-comparison.md)')
    ax.set_title(title)
    ax.legend(['Electron', 'MakaLight'], loc='upper right')
    fig.tight_layout()
    fig.savefig(out / fname, dpi=150)
    plt.close(fig)

plot_group([m for m in data['metrics'] if m['id'] in ['idle_ram_mb','streaming_ram_mb','idle_cpu_pct','streaming_cpu_pct']], 'maka-resource-ram-cpu.png', 'RAM & CPU projections')
plot_group([m for m in data['metrics'] if m['id'] in ['installer_download_mb','installed_disk_mb','cold_start_s','child_process_count','gpu_vram_mb']], 'maka-resource-footprint.png', 'Footprint projections')
idx = data['sessionCostIndex']
fig, ax = plt.subplots(figsize=(6,3))
ax.bar(['Electron\\n(streaming)', 'MakaLight\\n(streaming)'], [100, idx['makalightIndex']['mid']], color=[colors['electron'], colors['makalight']])
ax.set_ylabel('Relative index')
ax.set_title('Session cost index (mid estimate)')
fig.tight_layout()
fig.savefig(out / 'maka-resource-session-index.png', dpi=150)
plt.close(fig)
print('wrote pngs to', out)
`

const pip = spawnSync('python3', ['-m', 'pip', 'install', '-q', 'matplotlib'], { stdio: 'inherit' })
if (pip.status === 0) {
  const run = spawnSync('python3', ['-c', py], { stdio: 'inherit' })
  if (run.status !== 0) console.warn('PNG generation failed; SVG files still written.')
} else {
  console.warn('matplotlib not installed; SVG only.')
}

console.log('Wrote charts to', outDir)