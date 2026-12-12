#!/usr/bin/env node
/**
 * Capture MakaLight studio + settings from makalight:preview (Linux/CI).
 * Usage: node scripts/makalight-capture-current.mjs [outStudio] [outSettings]
 */
import { chromium } from 'playwright'
import { mkdirSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'

const root = join(dirname(fileURLToPath(import.meta.url)), '..')
const port = Number(process.env.MAKALIGHT_PREVIEW_PORT || 8765)
const outStudio = process.argv[2] || '/opt/cursor/artifacts/makalight-current-studio.png'
const outSettings = process.argv[3] || '/opt/cursor/artifacts/makalight-current-settings.png'

mkdirSync(dirname(outStudio), { recursive: true })
mkdirSync(dirname(outSettings), { recursive: true })

const browser = await chromium.launch({
  headless: true,
  args: ['--font-render-hinting=none'],
})
const page = await browser.newPage({ viewport: { width: 1280, height: 800 } })
await page.goto(`http://127.0.0.1:${port}/`, { waitUntil: 'networkidle' })

// MakaLight preview sets window.go — renderer skips intro; Electron still needs Stream click.
const introHidden = await page.evaluate(() => document.getElementById('app-intro')?.hidden === true)
if (!introHidden) {
  await page.click('#app-intro-stream', { timeout: 15_000 }).catch(async () => {
  // Fallback: force onboardingComplete via patched GetSettings for captures.
  await page.evaluate(() => {
    const base = window.go?.main?.App?.GetSettings?.() ?? {}
    window.go.main.App.GetSettings = () => ({ ...base, onboardingComplete: true })
    document.getElementById('app-intro')?.setAttribute('hidden', '')
    delete document.body.dataset.intro
  })
  })
}
await page.waitForSelector('#studio-layout', { state: 'visible', timeout: 15_000 }).catch(() => {})
await page.waitForTimeout(600)
await page.screenshot({ path: outStudio, fullPage: false })

await page.click('#btn-settings', { timeout: 10_000 }).catch(() => {})
const settingsVisible = await page
  .waitForSelector('#settings-view:not([hidden])', { state: 'visible', timeout: 8_000 })
  .catch(() => null)
if (!settingsVisible) {
  await page.evaluate(async () => {
    const maka = window.maka
    if (maka?.openSettings) {
      await maka.openSettings()
      return
    }
    const root = document.getElementById('settings-view')
    if (root) root.hidden = false
  })
}
await page.evaluate(() => {
  const root = document.getElementById('settings-view')
  const tab = document.querySelector('[data-settings-tab="video"]')
  tab?.click()
  if (root) root.dataset.settingsTab = 'video'
  for (const panel of document.querySelectorAll('.settings-panel')) {
    const active = panel.dataset.settingsPanel === 'video'
    panel.hidden = !active
    panel.classList.toggle('active', active)
  }
  for (const btn of document.querySelectorAll('.settings-tab')) {
    const active = btn.dataset.settingsTab === 'video'
    btn.classList.toggle('active', active)
  }
})
await page.waitForSelector('#settings-panel-video.active', { timeout: 10_000 })
await page.waitForTimeout(400)
await page.screenshot({ path: outSettings, fullPage: false })

await browser.close()
console.log('wrote', outStudio)
console.log('wrote', outSettings)