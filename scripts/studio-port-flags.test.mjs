#!/usr/bin/env node
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'

const root = join(dirname(fileURLToPath(import.meta.url)), '..')

const preload = readFileSync(join(root, 'src/preload/index.ts'), 'utf8')
const bridge = readFileSync(join(root, 'desktop-wails/frontend/maka-bridge.js'), 'utf8')
assert.match(preload, /getStudioPortFlags/)
assert.match(bridge, /getStudioPortFlags/)

const stubs = readFileSync(join(root, 'desktop-wails/app_stubs.go'), 'utf8')
assert.match(stubs, /"canOutputToDevice"/)
assert.doesNotMatch(stubs, /supported":\s*false/)
const updateGo = readFileSync(join(root, 'desktop-wails/app_update.go'), 'utf8')
assert.match(updateGo, /GetUpdateStatus/)
assert.doesNotMatch(stubs, /GetUpdateStatus/)

const flagsGo = readFileSync(join(root, 'desktop-wails/app_port_flags.go'), 'utf8')
for (const key of ['virtualCamera', 'phonePair', 'autoUpdate', 'minimizeToTrayWhileLive']) {
  assert.match(flagsGo, new RegExp(`"${key}"`))
}

const renderer = readFileSync(join(root, 'src/renderer/app.ts'), 'utf8')
assert.match(renderer, /applyStudioPortFlags/)
assert.match(renderer, /studioPortFlagsReady/)

console.log('studio-port-flags.test.mjs ok')
