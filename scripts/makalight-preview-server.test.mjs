#!/usr/bin/env node
import assert from 'node:assert/strict'
import { spawn } from 'node:child_process'
import { createConnection } from 'node:net'
import { fileURLToPath } from 'node:url'
import { dirname, join } from 'node:path'

const root = join(dirname(fileURLToPath(import.meta.url)), '..')

function waitForPort(port, deadlineMs = 10_000) {
  return new Promise((resolve, reject) => {
    const start = Date.now()
    const tryOnce = () => {
      const socket = createConnection({ port, host: '127.0.0.1' }, () => {
        socket.end()
        resolve()
      })
      socket.on('error', () => {
        if (Date.now() - start > deadlineMs) reject(new Error('preview port timeout'))
        else setTimeout(tryOnce, 150)
      })
    }
    tryOnce()
  })
}

const port = 18765
const child = spawn(process.execPath, ['scripts/makalight-preview-server.mjs'], {
  cwd: root,
  env: { ...process.env, MAKALIGHT_PREVIEW_PORT: String(port) },
  stdio: 'ignore',
})

try {
  await waitForPort(port)
  const mock = await fetch(`http://127.0.0.1:${port}/preview-bridge-mock.js`).then((r) => r.text())
  assert.match(mock, /ListGpuOptions/)
  assert.match(mock, /SetMode/)

  const html = await fetch(`http://127.0.0.1:${port}/`).then((r) => r.text())
  assert.match(html, /preview-bridge-mock\.js/)
  console.log('makalight-preview-server.test.mjs: ok')
} finally {
  child.kill('SIGTERM')
}