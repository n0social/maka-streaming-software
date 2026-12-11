import { strict as assert } from 'node:assert'
import { readFileSync, writeFileSync } from 'node:fs'
import { join, dirname } from 'node:path'
import { fileURLToPath } from 'node:url'
import { execFileSync } from 'node:child_process'

const root = join(dirname(fileURLToPath(import.meta.url)), '..')
const indexPath = join(root, 'desktop-wails', 'frontend', 'dist', 'index.html')
const backup = readFileSync(indexPath)

function run() {
  return execFileSync('node', ['scripts/verify-makalight-dist.mjs'], { cwd: root, encoding: 'utf8' })
}

try {
  writeFileSync(indexPath, '<html><body><div id="studio-source-browser"></div></body></html>')
  let failed = false
  try {
    run()
  } catch {
    failed = true
  }
  assert.equal(failed, true, 'preview stub must fail verify')

  const studio = readFileSync(join(root, 'src', 'renderer', 'app.html'), 'utf8')
  assert.ok(studio.length > 2048)
  writeFileSync(indexPath, studio)
  const out = run()
  assert.match(out, /verify-makalight-dist: ok/)

  console.log('verify-makalight-dist.test.mjs: ok')
} finally {
  writeFileSync(indexPath, backup)
}