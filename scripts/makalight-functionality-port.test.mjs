#!/usr/bin/env node
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { join, dirname } from 'node:path'
import { fileURLToPath } from 'node:url'

const root = join(dirname(fileURLToPath(import.meta.url)), '..')
const doc = readFileSync(join(root, 'docs/makalight-functionality-port.md'), 'utf8')

assert.match(doc, /v2\.8\.3/)
assert.match(doc, /0\.1\.6/)
assert.match(doc, /\| P0 \|/)
assert.match(doc, /\| P1 \|/)
assert.match(doc, /\| P2 \|/)
assert.match(doc, /btn-go-live-sidebar/)
assert.match(doc, /PickSceneImageFile/)
assert.match(doc, /SaveRecording/)
assert.match(doc, /ListCaptureSources/)

const appTs = readFileSync(join(root, 'src/renderer/app.ts'), 'utf8')
assert.match(appTs, /isMakaLightShell\(\)\) return/)
assert.match(appTs, /bindStreamInfoEditors/)

const appHtml = readFileSync(join(root, 'src/renderer/app.html'), 'utf8')
assert.match(appHtml, /stream-title-input/)

const onboardingCss = readFileSync(join(root, 'src/renderer/onboarding.css'), 'utf8')
assert.match(onboardingCss, /\.onboarding[\s\S]*pointer-events:\s*none/)

assert.match(
  readFileSync(join(root, 'desktop-wails/app_addon_settings.go'), 'utf8'),
  /GetAddonSettings/,
)

assert.match(readFileSync(join(root, 'desktop-wails/app_tray.go'), 'utf8'), /maybeMinimizeToTrayOnClose/)

assert.match(
  readFileSync(join(root, 'desktop-wails/internal/relay/config.go'), 'utf8'),
  /BuildConfigFromSettings/,
)
assert.match(
  readFileSync(join(root, 'desktop-wails/app_relay_config.go'), 'utf8'),
  /syncRelayConfigFromSettings/,
)
assert.match(doc, /BuildConfigFromSettings/)

console.log('makalight-functionality-port.test.mjs ok')