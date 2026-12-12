#!/usr/bin/env node
/**
 * Summarize staged build/bin footprint (file count + disk) for install-time estimates.
 * Usage: node scripts/makalight-stage-audit.mjs [build/bin]
 */
import { existsSync, readdirSync, statSync } from 'node:fs'
import { isAbsolute, join, dirname } from 'node:path'
import { fileURLToPath } from 'node:url'

const root = join(dirname(fileURLToPath(import.meta.url)), '..')
const argBin = process.argv[2]
const binDir = argBin
  ? isAbsolute(argBin)
    ? argBin
    : join(process.cwd(), argBin)
  : join(root, 'desktop-wails', 'build', 'bin')

/** @param {string} dir @param {{ files: number, bytes: number, buckets?: Record<string, {files: number, bytes: number}> }} stats */
function walk(dir, stats) {
  if (!existsSync(dir)) return
  for (const name of readdirSync(dir)) {
    const p = join(dir, name)
    let st
    try {
      st = statSync(p)
    } catch {
      continue
    }
    if (st.isDirectory()) {
      walk(p, stats)
      continue
    }
    stats.files += 1
    stats.bytes += st.size
    if (stats.buckets) {
      const top = p.slice(binDir.length + 1).split(/[\\/]/)[0] || '(root)'
      const bucket = stats.buckets[top] || { files: 0, bytes: 0 }
      bucket.files += 1
      bucket.bytes += st.size
      stats.buckets[top] = bucket
    }
  }
}

function main() {
  if (!existsSync(binDir)) {
    console.error('missing', binDir, '— run makalight-stage first')
    process.exit(1)
  }
  const stats = { files: 0, bytes: 0, buckets: {} }
  walk(binDir, stats)
  const mb = (stats.bytes / (1024 * 1024)).toFixed(1)
  console.log(`makalight-stage-audit: ${binDir}`)
  console.log(`  total: ${stats.files} files, ${mb} MiB`)
  for (const key of Object.keys(stats.buckets).sort()) {
    const b = stats.buckets[key]
    console.log(`  ${key}: ${b.files} files, ${(b.bytes / (1024 * 1024)).toFixed(1)} MiB`)
  }
}

main()