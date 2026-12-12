#!/usr/bin/env node
/**
 * Capture MakaLight studio + settings from makalight:preview (Linux/CI).
 * Requires: npm run makalight:bundle, preview server, playwright (`npm install --no-save playwright`).
 */
import { chromium } from 'playwright'
import { mkdirSync } from 'node:fs'
import { dirname } from 'node:path'

const port = Number(process.env.MAKALIGHT_PREVIEW_PORT || 8765)
const outStudio = process.argv[2] || '/opt/cursor/artifacts/makalight-current-studio.png'
const outSettings = process.argv[3] || '/opt/cursor/artifacts/makalight-current-settings.png'

mkdirSync(dirname(outStudio), { recursive: true })
mkdirSync(dirname(outSettings), { recursive: true })

const browser = await chromium.launch({ headless: true })
const page = await browser.newPage({ viewport: { width: 1280, height: 800 } })
await page.goto(`http://127.0.0.1:${port}/`, { waitUntil: 'networkidle' })
await page.waitForTimeout(1200)
await page.click('#app-intro-stream').catch(() => {})
await page.waitForSelector('#btn-settings', { state: 'visible', timeout: 15_000 })
await page.waitForTimeout(400)
await page.screenshot({ path: outStudio, fullPage: false })

await page.click('#btn-settings')
await page.waitForSelector('body[data-mode="settings"]', { timeout: 12_000 })
await page.click('[data-settings-tab="video"]')
await page.waitForTimeout(400)
await page.screenshot({ path: outSettings, fullPage: false })

await browser.close()
console.log('wrote', outStudio)
console.log('wrote', outSettings)