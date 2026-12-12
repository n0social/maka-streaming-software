#!/usr/bin/env node
/**
 * Windows game-audio worker — same loopback-capture package as Electron main.
 * Framed PCM on stdout: uint32le length + raw PCM bytes (repeated).
 * stderr: WINDOW_AUDIO_READY or WINDOW_AUDIO_ERROR <message> before any PCM.
 */
import { createRequire } from 'node:module'

const pid = Number(process.argv[2])
if (!Number.isInteger(pid) || pid <= 0) {
  console.error('usage: window-audio-worker.mjs <pid>')
  process.exit(1)
}

const require = createRequire(import.meta.url)
let LoopbackCapture
try {
  ;({ LoopbackCapture } = require('loopback-capture'))
} catch (err) {
  console.error('loopback-capture unavailable:', err)
  process.exit(2)
}

const cap = new LoopbackCapture()
let stdoutOk = true
let shuttingDown = false

function reportStartError(err) {
  const msg = err instanceof Error ? err.message : String(err)
  try {
    process.stderr.write(`WINDOW_AUDIO_ERROR ${msg}\n`)
  } catch {}
  try { cap.stop() } catch {}
  process.exit(3)
}

function shutdown(code = 0) {
  if (shuttingDown) return
  shuttingDown = true
  try { cap.stop() } catch {}
  process.exit(code)
}

for (const sig of ['SIGTERM', 'SIGINT']) {
  process.on(sig, () => shutdown(0))
}

process.stdout.on('error', (err) => {
  if (err && err.code === 'EPIPE') { shutdown(0); return }
  stdoutOk = false
  shutdown(1)
})

process.on('uncaughtException', (err) => reportStartError(err))
process.on('unhandledRejection', (err) => reportStartError(err))

let writeChain = Promise.resolve()

function writeAll(parts) {
  return new Promise((resolve, reject) => {
    let index = 0
    const writeNext = () => {
      if (index >= parts.length) { resolve(); return }
      const chunk = parts[index]
      const canContinue = process.stdout.write(chunk, (err) => {
        if (err) { reject(err); return }
        index += 1
        writeNext()
      })
      if (!canContinue) process.stdout.once('drain', writeNext)
      else if (index < parts.length) { index += 1; writeNext() }
    }
    writeNext()
  })
}

function queuePcmFrame(chunk) {
  if (!stdoutOk || shuttingDown) return
  const buf = Buffer.isBuffer(chunk) ? chunk : Buffer.from(chunk)
  const header = Buffer.alloc(4)
  header.writeUInt32LE(buf.length, 0)
  writeChain = writeChain.then(() => writeAll([header, buf])).catch((err) => {
    if (err && err.code === 'EPIPE') { shutdown(0); return }
    stdoutOk = false
    shutdown(1)
  })
}

try {
  cap.start(pid, queuePcmFrame)
  process.stderr.write('WINDOW_AUDIO_READY\n')
} catch (err) {
  reportStartError(err)
}
