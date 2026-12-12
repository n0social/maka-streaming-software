#!/usr/bin/env node
import { chromium } from 'playwright'
import { mkdirSync } from 'node:fs'
import { dirname } from 'node:path'
const port = Number(process.env.MAKALIGHT_PREVIEW_PORT || 8765)
const outStudio = process.argv[2] || '/opt/cursor/artifacts/makalight-current-studio.png'
const outProgramStream = process.argv[4] || ''
mkdirSync(dirname(outStudio), { recursive: true })
if (outProgramStream) mkdirSync(dirname(outProgramStream), { recursive: true })
const browser = await chromium.launch({ headless: true })
const page = await browser.newPage({ viewport: { width: 1280, height: 800 } })
await page.goto(`http://127.0.0.1:${port}/`, { waitUntil: 'networkidle' })
await page.waitForFunction(() => {
  const t = document.getElementById('stream-title-text')?.textContent?.trim()
  return Boolean(t) && document.getElementById('program-label')
}, { timeout: 20_000 })
await page.waitForTimeout(400)
await page.screenshot({ path: outStudio, fullPage: false })
if (outProgramStream) {
  const clip = await page.evaluate(() => {
    const program = document.querySelector('.program-column')
    const stream = document.querySelector('.studio-block-stream-info')
    const r1 = program.getBoundingClientRect()
    const r2 = stream.getBoundingClientRect()
    return { x: Math.floor(Math.min(r1.left,r2.left)), y: Math.floor(Math.min(r1.top,r2.top)), width: Math.ceil(Math.max(r1.right,r2.right)-Math.min(r1.left,r2.left)), height: Math.ceil(Math.max(r1.bottom,r2.bottom)-Math.min(r1.top,r2.top)) }
  })
  await page.screenshot({ path: outProgramStream, clip })
  console.log('wrote', outProgramStream)
}
await browser.close()
console.log('wrote', outStudio)
