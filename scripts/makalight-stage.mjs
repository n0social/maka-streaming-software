#!/usr/bin/env node
/**
 * Stage relay (+ optional Node) beside MakaLight.exe for Windows packaging.
 * Usage: node scripts/makalight-stage.mjs [path-to-build-bin]
 */
import { cpSync, existsSync, mkdirSync, rmSync, readFileSync, writeFileSync } from 'node:fs'
import { join, dirname } from 'node:path'
import { fileURLToPath } from 'node:url'

const root = join(dirname(fileURLToPath(import.meta.url)), '..')
const binDir =
  process.argv[2] ||
  join(root, 'desktop-wails', 'build', 'bin')

if (!existsSync(binDir)) {
  mkdirSync(binDir, { recursive: true })
}

const relaySrc = join(root, 'relay')
const relayDest = join(binDir, 'relay')

const windowAudioPkgs = ['loopback-capture', 'bindings', 'file-uri-to-path']
if (!existsSync(join(relaySrc, 'src', 'index.mjs'))) {
  console.error('relay missing — run npm run prepare:relay')
  process.exit(1)
}

rmSync(relayDest, { recursive: true, force: true })
cpSync(relaySrc, relayDest, {
  recursive: true,
  dereference: true,
  filter: (src) => {
    if (/[\\/]node_modules[\\/]\.cache([\\/]|$)/.test(src)) return false
    if (/[\\/]node_modules[\\/]@types([\\/]|$)/.test(src)) return false
    // Windows npm can junction the monorepo root here — NSIS File /r then packs the whole repo.
    if (/[\\/]node_modules[\\/]maka([\\/]|$)/.test(src)) return false
    if (/[\\/]relay[\\/]benchmark([\\/]|$)/.test(src)) return false
    if (/[\\/]\.git([\\/]|$)/.test(src)) return false
    return true
  },
})

const nodeStage = process.env.MAKA_NODE_STAGE
if (nodeStage) {
  if (!existsSync(nodeStage)) {
    console.error('MAKA_NODE_STAGE missing file:', nodeStage)
    process.exit(1)
  }
  const nodeDest = join(binDir, 'node')
  mkdirSync(nodeDest, { recursive: true })
  cpSync(nodeStage, join(nodeDest, 'node.exe'))
  console.log('staged node.exe')
} else if (process.env.CI) {
  console.error('CI build requires MAKA_NODE_STAGE (portable node.exe for relay)')
  process.exit(1)
}

const version = JSON.parse(readFileSync(join(root, 'desktop-wails', 'wails.json'), 'utf8')).info
  .productVersion
writeStageManifest(binDir, version)

console.log(`staged relay → ${relayDest}`)

stageWindowAudio(binDir)

console.log(`staged window-audio → ${join(binDir, 'window-audio')}`)

function stageWindowAudio(binDir) {
  const waDir = join(binDir, 'window-audio')
  const nmDir = join(waDir, 'node_modules')
  mkdirSync(nmDir, { recursive: true })
  const workerSrc = join(root, 'desktop-wails', 'scripts', 'window-audio-worker.mjs')
  if (!existsSync(workerSrc)) {
    console.error('missing window-audio-worker.mjs')
    process.exit(1)
  }
  cpSync(workerSrc, join(waDir, 'window-audio-worker.mjs'))
  for (const pkg of windowAudioPkgs) {
    const src = join(root, 'node_modules', pkg)
    if (!existsSync(src)) {
      console.error(`missing ${pkg} — run npm ci`)
      process.exit(1)
    }
    cpSync(src, join(nmDir, pkg), { recursive: true, dereference: true })
  }
}

function writeStageManifest(dir, productVersion) {
  const manifest = {
    product: 'MakaLight',
    version: productVersion,
    relay: '0.1.1',
    layout: ['MakaLight.exe', 'relay/', 'node/node.exe (optional)', 'window-audio/'],
  }
  const path = join(dir, 'makalight-bundle.json')
  writeFileSync(path, `${JSON.stringify(manifest, null, 2)}\n`, 'utf8')
}