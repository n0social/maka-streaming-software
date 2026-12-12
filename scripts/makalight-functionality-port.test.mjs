#!/usr/bin/env node
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { join, dirname } from 'node:path'
import { fileURLToPath } from 'node:url'

const root = join(dirname(fileURLToPath(import.meta.url)), '..')
const doc = readFileSync(join(root, 'docs/makalight-functionality-port.md'), 'utf8')
assert.match(doc, /Active scene on relaunch/)
const appTs = readFileSync(join(root, 'src/renderer/app.ts'), 'utf8')
assert.match(appTs, /coerceActiveScene\(s\.activeScene, customScenes\)/)
assert.match(appTs, /setSettings\(\{ activeScene: sceneTemplate \}\)/)
assert.match(readFileSync(join(root, 'src/main/settings-store.ts'), 'utf8'), /activeScene: DEFAULT_ACTIVE_SCENE/)
console.log('makalight-functionality-port.test.mjs ok')
