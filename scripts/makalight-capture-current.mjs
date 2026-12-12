#!/usr/bin/env node
/**
 * Capture MakaLight studio from makalight:preview (Linux/CI).
 *
 * Usage:
 *   node scripts/makalight-capture-current.mjs [outStudio] [outTopbar] [outProgramStream]
 */
import { chromium } from 'playwright'
import { mkdirSync } from 'node:fs'
import { dirname } from 'node:path'

const port = Number(process.env.MAKALIGHT_PREVIEW_PORT || 8765)
const defaultDir = '/opt/cursor/artifacts'
const outStudio = process.argv[2] || `${defaultDir}/makalight-current-studio.png`
const outTopbar = process.argv[3] || `${defaultDir}/makalight-light-topbar.png`
const outProgramStream = process.argv[4] || ''

for (const file of [outStudio, outTopbar, outProgramStream].filter(Boolean)) {
  mkdirSync(dirname(file), { recursive: true })
}

async function prepareStudioPage(page) {
  await page.goto(`http://127.0.0.1:${port}/`, { waitUntil: 'networkidle' })

  if ((await page.evaluate(() => document.getElementById('app-intro')?.hidden)) !== true) {
    await page.click('#app-intro-stream', { timeout: 15_000 }).catch(async () => {
      await page.evaluate(() => {
        const app = window.go?.main?.App
        if (app?.GetSettings) {
          const base = app.GetSettings() ?? {}
          app.GetSettings = () => ({ ...base, onboardingComplete: true })
        }
        document.getElementById('app-intro')?.setAttribute('hidden', '')
        delete document.body.dataset.intro
      })
    })
  }

  await page.waitForSelector('header.topbar', { state: 'visible', timeout: 15_000 })
  await page.waitForSelector('#btn-settings', { state: 'visible', timeout: 15_000 })
  await page
    .waitForFunction(
      () => {
        const app = document.querySelector('.app')
        if (!app || getComputedStyle(app).display !== 'grid') return false
        const topbar = document.querySelector('header.topbar')
        const sidebar = document.querySelector('.studio-sidebar')
        const program = document.querySelector('.program-column')
        if (!topbar || !sidebar || !program) return false
        return topbar.getBoundingClientRect().height >= 30 && sidebar.getBoundingClientRect().height > 200
      },
      { timeout: 15_000 },
    )
    .catch(() => {})

  await page.evaluate(() => {
    document.body.dataset.mode = 'studio'
    document.getElementById('settings-view')?.setAttribute('hidden', '')
    document.getElementById('onboarding-root')?.setAttribute('hidden', '')
    document.querySelectorAll('.studio-source-picker').forEach((el) => {
      el.hidden = true
    })
    document.querySelectorAll('dialog[open]').forEach((dialog) => dialog.close())
    const intro = document.getElementById('app-intro')
    if (intro) intro.hidden = true
    delete document.body.dataset.intro
  })

  await page
    .waitForSelector('#stream-title-text[data-placeholder="1"]', { timeout: 12_000 })
    .catch(() => page.waitForSelector('.program-column', { state: 'visible', timeout: 8_000 }))
  await page.waitForTimeout(400)
}

const browser = await chromium.launch({
  headless: true,
  args: ['--font-render-hinting=none'],
})
const page = await browser.newPage({ viewport: { width: 1280, height: 800 } })
await prepareStudioPage(page)

await page.screenshot({ path: outStudio, fullPage: false })
await page.screenshot({ path: outTopbar, fullPage: false })

if (outProgramStream) {
  const clip = await page.evaluate(() => {
    const program = document.querySelector('.program-column')
    const stream = document.querySelector('.studio-block-stream-info')
    if (!program || !stream) return null
    const r1 = program.getBoundingClientRect()
    const r2 = stream.getBoundingClientRect()
    return {
      x: Math.floor(Math.min(r1.left, r2.left)),
      y: Math.floor(Math.min(r1.top, r2.top)),
      width: Math.ceil(Math.max(r1.right, r2.right) - Math.min(r1.left, r2.left)),
      height: Math.ceil(Math.max(r1.bottom, r2.bottom) - Math.min(r1.top, r2.top)),
    }
  })
  if (clip?.width > 0 && clip?.height > 0) {
    await page.screenshot({ path: outProgramStream, clip })
    console.log('wrote', outProgramStream)
  }
}

await browser.close()
console.log('wrote', outStudio)
console.log('wrote', outTopbar)