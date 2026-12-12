#!/usr/bin/env node
import { strict as assert } from 'node:assert'
import { mkdtempSync, rmSync, existsSync } from 'node:fs'
import { join, dirname } from 'node:path'
import { tmpdir } from 'node:os'
import { spawnSync } from 'node:child_process'
import { fileURLToPath } from 'node:url'

const root = join(dirname(fileURLToPath(import.meta.url)), '..')
const binDir = mkdtempSync(join(tmpdir(), 'makalight-stage-wa-'))

const stage = spawnSync('node', [join(root, 'scripts', 'makalight-stage.mjs'), binDir], {
  cwd: root,
  encoding: 'utf8',
  env: { ...process.env, CI: '' },
})
if (stage.status !== 0) {
  console.error(stage.stdout, stage.stderr)
  process.exit(stage.status ?? 1)
}

const worker = join(binDir, 'window-audio', 'window-audio-worker.mjs')
const loopback = join(binDir, 'window-audio', 'node_modules', 'loopback-capture', 'package.json')
assert.ok(existsSync(worker), worker)
assert.ok(existsSync(loopback), loopback)

rmSync(binDir, { recursive: true, force: true })
console.log('makalight-stage-window-audio.test.mjs: ok')