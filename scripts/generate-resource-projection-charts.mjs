#!/usr/bin/env node
/**
 * Render benchmark/projections.json to SVG (+ PNG when matplotlib is available).
 * Usage: node scripts/generate-resource-projection-charts.mjs [--out dir] [--artifacts]
 */
import { copyFileSync, existsSync, mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import { dirname, join, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import { spawnSync } from 'node:child_process'

const __dirname = dirname(fileURLToPath(import.meta.url))
const root = join(__dirname, '..')
const projectionsPath = join(root, 'benchmark', 'projections.json')
const raw = readFileSync(projectionsPath, 'utf8')
const data = JSON.parse(raw)

const STACK_KEYS = ['electron', 'makalight', 'obs']
const colors = { electron: '#4f6ef7', makalight: '#2da87a', obs: '#e85d04' }
const labels = {
  electron: 'Maka Studio (Electron)',
  makalight: 'MakaLight (Wails)',
  obs: 'OBS Studio',
}

function validateProjections(doc) {
  if (!doc.meta?.stacks) throw new Error('meta.stacks missing')
  for (const key of STACK_KEYS) {
    if (!doc.meta.stacks[key]) throw new Error(`meta.stacks.${key} missing`)
  }
  for (const m of doc.metrics) {
    for (const key of STACK_KEYS) {
      const r = m[key]
      if (!r || typeof r.low !== 'number' || typeof r.mid !== 'number' || typeof r.high !== 'number') {
        throw new Error(`metric ${m.id}: invalid range for ${key}`)
      }
      if (r.low > r.mid || r.mid > r.high) {
        throw new Error(`metric ${m.id}: low/mid/high not ordered for ${key}`)
      }
    }
  }
  console.log('projections.json: validated', doc.metrics.length, 'metrics ×', STACK_KEYS.length, 'stacks')
}

validateProjections(data)

const outArg = process.argv.indexOf('--out')
const outDir = resolve(outArg >= 0 && process.argv[outArg + 1] ? process.argv[outArg + 1] : join(root, 'docs', 'paper', 'figures'))
const copyArtifacts = process.argv.includes('--artifacts')
const artifactsDir = '/opt/cursor/artifacts'
mkdirSync(outDir, { recursive: true })
if (copyArtifacts) mkdirSync(artifactsDir, { recursive: true })

function rangeBarSvg({ title, subtitle, items, width = 960, rowH = 68, pad = { t: 56, r: 24, b: 32, l: 240 } }) {
  const n = items.length
  const height = pad.t + pad.b + n * rowH
  const plotW = width - pad.l - pad.r
  const maxHigh = Math.max(...items.flatMap((m) => STACK_KEYS.map((k) => m[k].high)))
  const scale = (v) => pad.l + (v / maxHigh) * plotW

  let body = ''
  items.forEach((m, i) => {
    const y = pad.t + i * rowH + 8
    const label = m.name + (m.kind === 'measured' ? ' [measured]' : ' [est.]')
    body += `<text x="${pad.l - 8}" y="${y + 20}" text-anchor="end" font-size="12" fill="#333">${escapeXml(label)}</text>\n`
    STACK_KEYS.forEach((key, ki) => {
      const r = m[key]
      const yb = y + ki * 14
      const x1 = scale(r.low)
      const x2 = scale(r.high)
      const xm = scale(r.mid)
      body += `<line x1="${x1}" y1="${yb + 6}" x2="${x2}" y2="${yb + 6}" stroke="${colors[key]}" stroke-width="5" stroke-linecap="round"/>\n`
      body += `<circle cx="${xm}" cy="${yb + 6}" r="3.5" fill="${colors[key]}"/>\n`
    })
  })

  let lx = pad.l
  const legend = STACK_KEYS.map((key) => {
    const block = `
    <rect x="${lx}" y="16" width="12" height="12" fill="${colors[key]}"/>
    <text x="${lx + 18}" y="26" font-size="11">${escapeXml(labels[key])}</text>`
    lx += key === 'electron' ? 195 : key === 'makalight' ? 160 : 140
    return block
  }).join('')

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
  title: 'RAM & CPU projections (three-way, conservative ranges)',
  subtitle: 'Bar = low–high; dot = mid. OBS runtime = third-party estimates — see makalight-resource-comparison.md.',
  items: ramCpuItems,
})
const footSvg = rangeBarSvg({
  title: 'Distribution & runtime footprint (three-way)',
  subtitle: 'Maka installer sizes measured from GitHub; OBS installer measured v33.0.3; other OBS rows third-party estimates.',
  items: footprintItems,
})

const chartBasenames = ['maka-resource-ram-cpu', 'maka-resource-footprint', 'maka-resource-session-index']

writeFileSync(join(outDir, 'maka-resource-ram-cpu.svg'), ramSvg)
writeFileSync(join(outDir, 'maka-resource-footprint.svg'), footSvg)

const idx = data.sessionCostIndex
const w = 560
const h = 240
const barMaxH = 110
const baseY = 200
const bars = [
  { label: 'Electron', val: 100, key: 'electron' },
  { label: 'MakaLight', val: idx.makalightIndex.mid, key: 'makalight' },
  { label: 'OBS', val: idx.obsIndex.mid, key: 'obs' },
]
const barW = 120
const gap = 40
const startX = (w - (bars.length * barW + (bars.length - 1) * gap)) / 2
const sessionBars = bars
  .map((b, i) => {
    const x = startX + i * (barW + gap)
    const bh = (b.val / 100) * barMaxH
    return `<rect x="${x}" y="${baseY - bh}" width="${barW}" height="${bh}" fill="${colors[b.key]}" rx="4"/>
  <text x="${x + barW / 2}" y="${baseY + 18}" text-anchor="middle" font-size="11">${escapeXml(b.label)}</text>
  <text x="${x + barW / 2}" y="${baseY - bh - 6}" text-anchor="middle" font-size="11" font-weight="600">${b.val}</text>`
  })
  .join('\n')

const sessionSvg = `<?xml version="1.0" encoding="UTF-8"?>
<svg xmlns="http://www.w3.org/2000/svg" width="${w}" height="${h}">
  <rect width="100%" height="100%" fill="#fafafa"/>
  <text x="20" y="28" font-size="14" font-weight="600">Streaming session cost index (relative)</text>
  <text x="20" y="48" font-size="10" fill="#555">${escapeXml(idx.description)}</text>
  ${sessionBars}
  <text x="20" y="${h - 12}" font-size="9" fill="#666">Flat across ${idx.sessionsHours.join('h / ')}h — mid estimates; Electron baseline = 100.</text>
</svg>`
writeFileSync(join(outDir, 'maka-resource-session-index.svg'), sessionSvg)

function writeDashboard() {
  const html = `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8"/>
  <title>Maka vs OBS resource projections</title>
  <style>
    body { font-family: system-ui, sans-serif; max-width: 960px; margin: 2rem auto; padding: 0 1rem; background: #f8f9fa; }
    h1 { font-size: 1.35rem; }
    figure { margin: 1.5rem 0; background: #fff; border-radius: 8px; padding: 1rem; box-shadow: 0 1px 3px rgba(0,0,0,.08); }
    img { max-width: 100%; height: auto; }
    figcaption { font-size: 0.85rem; color: #555; margin-top: 0.5rem; }
    p.note { font-size: 0.9rem; color: #444; }
  </style>
</head>
<body>
  <h1>Resource projections: Maka Studio · MakaLight · OBS</h1>
  <p class="note">OBS runtime numbers are <strong>third-party estimates</strong>. Regenerate: <code>npm run plot:projections</code>. Source: <code>benchmark/projections.json</code>.</p>
  <figure><img src="maka-resource-ram-cpu.png" alt="RAM and CPU ranges"/><figcaption>RAM &amp; CPU (low–mid–high)</figcaption></figure>
  <figure><img src="maka-resource-footprint.png" alt="Footprint"/><figcaption>Installer, disk, startup, processes, VRAM</figcaption></figure>
  <figure><img src="maka-resource-session-index.png" alt="Session index"/><figcaption>Streaming session cost index (Electron = 100)</figcaption></figure>
</body>
</html>`
  writeFileSync(join(outDir, 'makalight-resource-dashboard.html'), html)
}

writeDashboard()

const py = `import json, matplotlib
matplotlib.use('Agg')
import matplotlib.pyplot as plt
from pathlib import Path
out = Path(${JSON.stringify(outDir)})
data = json.loads(Path(${JSON.stringify(projectionsPath)}).read_text())
colors = {'electron': '#4f6ef7', 'makalight': '#2da87a', 'obs': '#e85d04'}
keys = ['electron', 'makalight', 'obs']
labels = ['Maka Electron', 'MakaLight', 'OBS Studio']

def plot_group(metrics, fname, title):
    names = [m['name'] + (' *' if m['kind']=='measured' else '') for m in metrics]
    y = range(len(names))
    fig, ax = plt.subplots(figsize=(10, max(3.5, len(names)*0.65)))
    for i, m in enumerate(metrics):
        for j, key in enumerate(keys):
            r = m[key]
            offs = (j - 1) * 0.18
            ax.hlines(i+offs, r['low'], r['high'], colors=colors[key], linewidth=5)
            ax.plot(r['mid'], i+offs, 'o', color=colors[key], markersize=6)
    ax.set_yticks(list(y))
    ax.set_yticklabels(names)
    ax.set_xlabel('Value (mixed units — see makalight-resource-comparison.md)')
    ax.set_title(title)
    handles = [plt.Line2D([0],[0], color=colors[k], lw=4) for k in keys]
    ax.legend(handles, labels, loc='upper right')
    fig.tight_layout()
    fig.savefig(out / fname, dpi=150)
    plt.close(fig)

plot_group([m for m in data['metrics'] if m['id'] in ['idle_ram_mb','streaming_ram_mb','idle_cpu_pct','streaming_cpu_pct']], 'maka-resource-ram-cpu.png', 'RAM & CPU projections (three-way)')
plot_group([m for m in data['metrics'] if m['id'] in ['installer_download_mb','installed_disk_mb','cold_start_s','child_process_count','gpu_vram_mb']], 'maka-resource-footprint.png', 'Footprint projections (three-way)')
idx = data['sessionCostIndex']
fig, ax = plt.subplots(figsize=(7,3.2))
vals = [100, idx['makalightIndex']['mid'], idx['obsIndex']['mid']]
ax.bar(['Electron\\n(streaming)', 'MakaLight\\n(streaming)', 'OBS\\n(streaming)'], vals, color=[colors['electron'], colors['makalight'], colors['obs']])
ax.set_ylabel('Relative index')
ax.set_title('Session cost index (mid estimate, Electron=100)')
fig.tight_layout()
fig.savefig(out / 'maka-resource-session-index.png', dpi=150)
plt.close(fig)
for base in ['maka-resource-ram-cpu', 'maka-resource-footprint', 'maka-resource-session-index']:
    import shutil
    shutil.copy(out / (base + '.png'), out / (base + '-three-way.png'))
print('wrote pngs to', out)
`

const pip = spawnSync('python3', ['-m', 'pip', 'install', '-q', 'matplotlib'], { stdio: 'inherit' })
if (pip.status === 0) {
  const run = spawnSync('python3', ['-c', py], { stdio: 'inherit' })
  if (run.status !== 0) console.warn('PNG generation failed; SVG files still written.')
} else {
  console.warn('matplotlib not installed; SVG only.')
}

if (copyArtifacts) {
  for (const base of chartBasenames) {
    for (const ext of ['png', 'svg']) {
      const src = join(outDir, `${base}${ext === 'png' ? '-three-way' : ''}.${ext}`)
      const fallback = join(outDir, `${base}.${ext}`)
      try {
        copyFileSync(ext === 'png' && existsSync(src) ? src : fallback, join(artifactsDir, `${base}-three-way.${ext}`))
      } catch {
        /* png may be missing if matplotlib failed */
      }
    }
  }
  copyFileSync(join(outDir, 'makalight-resource-dashboard.html'), join(artifactsDir, 'makalight-resource-dashboard.html'))
}

console.log('Wrote charts to', outDir)