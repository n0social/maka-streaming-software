#!/usr/bin/env node
/**
 * Fail if desktop-wails/frontend/dist/index.html is the Wails preview stub
 * instead of the full Electron studio shell (see docs/makalight-port-status.md P0).
 */
import { readFileSync, statSync, existsSync } from 'node:fs'
import { join, dirname } from 'node:path'
import { fileURLToPath } from 'node:url'

const root = join(dirname(fileURLToPath(import.meta.url)), '..')
const indexPath = join(root, 'desktop-wails', 'frontend', 'dist', 'index.html')

/** Stub / placeholder builds are ~200 B; full studio HTML is much larger. */
const MIN_BYTES = 2048

/** Stable studio DOM markers from src/renderer/app.html (visible shell). */
const STUDIO_MARKERS = [
  'id="btn-go-live-sidebar"',
  'id="go-live-wizard-title-input"',
  'id="app-intro"',
  'assets/maka-wordmark.png',
  'id="wizard-platform-twitch"',
]

function main() {
  if (!existsSync(indexPath)) {
    console.error(`verify-makalight-dist: missing ${indexPath}`)
    console.error('Run: npm run makalight:bundle')
    process.exit(1)
  }

  const size = statSync(indexPath).size
  const html = readFileSync(indexPath, 'utf8')
  const visible = html.replace(/<!--[\s\S]*?-->/g, '')

  const errors = []
  if (size < MIN_BYTES) {
    errors.push(`index.html is ${size} bytes (< ${MIN_BYTES}); likely preview stub`)
  }
  for (const marker of STUDIO_MARKERS) {
    if (!visible.includes(marker)) {
      errors.push(`missing studio marker: ${marker}`)
    }
  }
  if (visible.includes('id="studio-source-browser"') && size < MIN_BYTES) {
    errors.push('preview stub detected (studio-source-browser placeholder)')
  }

  if (errors.length) {
    console.error('verify-makalight-dist: FAILED')
    for (const e of errors) console.error(`  - ${e}`)
    console.error('Run: npm run makalight:bundle')
    process.exit(1)
  }

  console.log(`verify-makalight-dist: ok (${size} bytes, ${STUDIO_MARKERS.length} markers)`)
}

main()