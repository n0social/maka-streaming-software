#!/usr/bin/env node
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { join, dirname } from 'node:path'
import { fileURLToPath } from 'node:url'
const root = join(dirname(fileURLToPath(import.meta.url)), '..')
const worker = readFileSync(join(root, 'desktop-wails', 'scripts', 'window-audio-worker.mjs'), 'utf8')
assert.match(worker, /WINDOW_AUDIO_READY/)
assert.match(worker, /WINDOW_AUDIO_ERROR/)
assert.match(worker, /EPIPE/)
assert.match(worker, /drain/)
console.log('window-audio-worker-contract.test.mjs ok')
