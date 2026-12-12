#!/usr/bin/env node
/**
 * Serves MakaLight frontend/dist for UI screenshots in CI/Linux.
 * Mocks go.main.App with Electron-shaped responses only (no extra UI fields).
 */
import { createServer } from 'node:http'
import { existsSync, readFileSync } from 'node:fs'
import { readFile as readFileAsync } from 'node:fs/promises'
import { join, dirname, extname } from 'node:path'
import { fileURLToPath } from 'node:url'

const root = join(dirname(fileURLToPath(import.meta.url)), '..')
const dist = join(root, 'desktop-wails', 'frontend', 'dist')
const port = Number(process.env.MAKALIGHT_PREVIEW_PORT || 8765)
const previewOnboardingComplete =
  process.env.MAKALIGHT_PREVIEW_ONBOARDING_COMPLETE !== '0' &&
  process.env.MAKALIGHT_PREVIEW_ONBOARDING_COMPLETE !== 'false'

const MAKALIGHT_PRODUCT_NAME = 'Maka Studio Light'
const PREVIEW_MOCK_SCRIPT = '/preview-bridge-mock.js'

const appVersion = (() => {
  try {
    const embedded = readFileSync(
      join(root, 'desktop-wails', 'internal', 'appmeta', 'product_version.txt'),
      'utf8',
    ).trim()
    if (embedded) return embedded
  } catch {
    // fall through
  }
  try {
    return JSON.parse(readFileSync(join(root, 'desktop-wails', 'wails.json'), 'utf8')).info
      .productVersion
  } catch {
    return '0.0.0'
  }
})()

const PREVIEW_MOCK_SCRIPT = '/preview-bridge-mock.js'

const MOCK_BRIDGE = `
(function () {
  const previewSettings = {
    bitrateProfile: '720p30', adaptiveEncode: true, startupMode: 'studio',
    onboardingComplete: ${previewOnboardingComplete}, setupWizardComplete: false,
    gpuPreference: 'default', videoEncoderPreference: 'auto',
    audioMicBitrateKbps: 128, audioDesktopBitrateKbps: 160,
    minimizeToTrayWhileLive: false, labMode: false, autoCheckUpdatesOnStartup: true,
    recordingSaveFolder: '',
    streamTitle: '', streamCategory: '', streamDescription: '', streamChannel: '',
    streamTwitchChatLink: '', streamYoutubeChatLink: '', streamIncludeChat: false,
    lastStreamPlatform: 'none',
    streamDestinations: { twitch: { enabled: false, key: '' }, youtube: { enabled: false, key: '' }, custom: { enabled: false, url: '', key: '' } },
  };
  window.go = { main: { App: {
  GetVersionInfo: () => ({
    appVersion: ${JSON.stringify(appVersion)},
    productName: ${JSON.stringify(MAKALIGHT_PRODUCT_NAME)},
    relayVersion: null,
    platform: 'linux',
  }),
  GetRelay: () => ({ lifecycle: 'stopped', health: null, status: null, error: null, pid: null }),
  GetSettings: () => ({ ...previewSettings }),
  SetSettings: (patch) => {
    Object.assign(previewSettings, patch || {});
    return { ...previewSettings };
  },
  PublishPlatformMetadata: () => ({ version: '0.1.1', twitch: { ok: false, message: 'preview mock' }, youtube: { ok: false, message: 'preview mock' } }),
  ListGpuOptions: () => ([
    { id: 'default', label: 'System default' },
    { id: 'integrated', label: 'Integrated graphics (when available)' },
  ]),
  GetMode: () => (document.body?.dataset?.mode || 'studio'),
  GetWorkspaceMode: () => 'studio',
  SetMode: (mode) => {
    if (typeof document !== 'undefined' && document.body) {
      document.body.dataset.mode = mode === 'settings' ? 'settings' : 'studio'
    }
    return mode
  },
  ExitSettingsMode: () => {
    if (typeof document !== 'undefined' && document.body) {
      document.body.dataset.mode = 'studio'
    }
    return null
  },
  ListCaptureSources: () => [],
  ListAddonPanels: () => [],
  GetStudioPortFlags: () => ({
    virtualCamera: false,
    phonePair: false,
    autoUpdate: true,
    minimizeToTrayWhileLive: false,
  }),
  GetPhonePair: () => ({ status: 'waiting', pairUrl: null, lanAddress: null, port: 38474 }),
  GetVcamCapability: () => ({
    canOutputToDevice: false,
    previewOnly: false,
    platform: 'linux',
    limitationMessage: 'Virtual camera is not available in Maka Studio Light yet.',
    recommendedFallback: null,
    mirrorWindow: false,
    devicePath: null,
  }),
  GetUpdateStatus: () => ({ state: 'idle' }),
  BrowserTabs: () => [],
  BrowserState: () => ({ url: '', title: '', canGoBack: false, canGoForward: false }),
}}};
  window.runtime = { EventsOn: () => () => {} };
})();
`

const mime = {
  '.html': 'text/html',
  '.js': 'text/javascript',
  '.css': 'text/css',
  '.json': 'application/json',
  '.png': 'image/png',
  '.jpg': 'image/jpeg',
  '.webp': 'image/webp',
}

const server = createServer(async (req, res) => {
  const url = (req.url || '/').split('?')[0]
  if (url === PREVIEW_MOCK_SCRIPT) {
    res.writeHead(200, { 'Content-Type': 'text/javascript' })
    res.end(MOCK_BRIDGE)
    return
  }
  const path = url === '/' ? '/app.html' : url
  const file = join(dist, path)
  if (!file.startsWith(dist) || !existsSync(file)) {
    res.writeHead(404)
    res.end('not found')
    return
  }
  let body = await readFileAsync(file)
  const isAppHtml = path.endsWith('app.html') || path.endsWith('index.html')
  if (isAppHtml) {
    let html = body.toString('utf8')
    if (!html.includes(PREVIEW_MOCK_SCRIPT)) {
      html = html.replace(
        '<script src="./maka-bridge.js"></script>',
        `<script src="${PREVIEW_MOCK_SCRIPT}"></script>\n    <script src="./maka-bridge.js"></script>`,
      )
    }
    body = Buffer.from(html, 'utf8')
  }
  res.writeHead(200, { 'Content-Type': mime[extname(file)] || 'application/octet-stream' })
  res.end(body)
})

server.listen(port, '127.0.0.1', () => {
  console.log(`MakaLight preview http://127.0.0.1:${port}/`)
})