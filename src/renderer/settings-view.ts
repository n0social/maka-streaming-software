import type { AppSettings, MakaBridge } from '../preload/index'

const SETTINGS_TAB_IDS = [
  'general',
  'streaming',
  'audio',
  'video',
  'recording',
  'help',
] as const

type SettingsTabId = (typeof SETTINGS_TAB_IDS)[number]

function isSettingsTabId(value: string): value is SettingsTabId {
  return (SETTINGS_TAB_IDS as readonly string[]).includes(value)
}
import { ENCODE_PROFILE_ORDER, encodeProfileSpec } from '../shared/stream-encode-profiles'
import {
  ELECTRON_STUDIO_PRODUCT_NAME,
  MAKALIGHT_STUDIO_PRODUCT_NAME,
} from '../shared/studio-product'

export type SettingsViewHooks = {
  onLabModeChange: (labMode: boolean) => void
  onEncodeProfileChange: (profile: AppSettings['bitrateProfile']) => void
  onAdaptiveEncodeChange: (enabled: boolean) => void
  onRecordingFolderChange: (folder: string) => void
  onRelayStudioSettingsChange: () => void
  onReplaySetup: () => void
  onReplayTour: () => void
  onCheckUpdates: () => void
}

function setActiveSettingsTab(root: HTMLElement, tabId: SettingsTabId): void {
  root.dataset.settingsTab = tabId
  for (const btn of root.querySelectorAll<HTMLButtonElement>('.settings-tab')) {
    const active = btn.dataset.settingsTab === tabId
    btn.classList.toggle('active', active)
    btn.setAttribute('aria-current', active ? 'page' : 'false')
  }
  for (const panel of root.querySelectorAll<HTMLElement>('.settings-panel')) {
    const active = panel.dataset.settingsPanel === tabId
    panel.classList.toggle('active', active)
    panel.hidden = !active
  }
}

function populateEncodeSelect(select: HTMLSelectElement): void {
  if (select.options.length > 0) return
  for (const id of ENCODE_PROFILE_ORDER) {
    const opt = document.createElement('option')
    opt.value = id
    opt.textContent = encodeProfileSpec(id).menuLabel
    select.appendChild(opt)
  }
}

function applySettingsToForm(s: AppSettings): void {
  ;(document.getElementById('set-tray-live') as HTMLInputElement).checked =
    s.minimizeToTrayWhileLive
  ;(document.getElementById('set-lab-mode') as HTMLInputElement).checked = s.labMode
  ;(document.getElementById('set-auto-update') as HTMLInputElement).checked =
    s.autoCheckUpdatesOnStartup
  const encodeSelect = document.getElementById('set-encode-profile') as HTMLSelectElement
  populateEncodeSelect(encodeSelect)
  encodeSelect.value = s.bitrateProfile
  const adaptive = document.getElementById('set-adaptive-encode') as HTMLInputElement | null
  if (adaptive) adaptive.checked = s.adaptiveEncode !== false
  ;(document.getElementById('set-mic-bitrate') as HTMLSelectElement).value = String(
    s.audioMicBitrateKbps,
  )
  ;(document.getElementById('set-desktop-bitrate') as HTMLSelectElement).value = String(
    s.audioDesktopBitrateKbps,
  )
  ;(document.getElementById('set-video-encoder') as HTMLSelectElement).value =
    s.videoEncoderPreference
  ;(document.getElementById('set-gpu-pref') as HTMLSelectElement).value = s.gpuPreference
  const folderInput = document.getElementById('set-recording-folder') as HTMLInputElement
  folderInput.value = s.recordingSaveFolder || ''
  folderInput.placeholder = s.recordingSaveFolder ? '' : 'Choose a folder…'
  const twitchClient = document.getElementById('set-twitch-client-id') as HTMLInputElement | null
  const twitchToken = document.getElementById('set-twitch-user-token') as HTMLInputElement | null
  const youtubeToken = document.getElementById('set-youtube-user-token') as HTMLInputElement | null
  if (twitchClient) twitchClient.value = s.twitchClientId || ''
  if (twitchToken) twitchToken.value = s.twitchUserToken || ''
  if (youtubeToken) youtubeToken.value = s.youtubeUserToken || ''
  const tab = s.settingsActiveTab
  if (isSettingsTabId(tab)) {
    setActiveSettingsTab(document.getElementById('settings-view') as HTMLElement, tab)
  }
}

function studioProductDisplayName(info: { productName?: string }): string {
  const fromBridge = info.productName?.trim()
  if (fromBridge) return fromBridge
  const isLight = Boolean(
    (window as unknown as { go?: { main?: { App?: unknown } } }).go?.main?.App,
  )
  return isLight ? MAKALIGHT_STUDIO_PRODUCT_NAME : ELECTRON_STUDIO_PRODUCT_NAME
}

export function applyStudioProductBranding(productName: string): void {
  const wordmark = document.querySelector<HTMLElement>('.brand-lockup .wordmark')
  if (wordmark) wordmark.textContent = productName
  const center = document.getElementById('topbar-center-title')
  if (center) center.textContent = productName
  document.title = `${productName} — Streaming`
}

async function refreshVersionLabels(maka: MakaBridge): Promise<void> {
  const info = await maka.getVersionInfo()
  const productName = studioProductDisplayName(info)
  applyStudioProductBranding(productName)
  const appLine = `App v${info.appVersion}`
  const relayLine = info.relayVersion ? `Relay v${info.relayVersion}` : 'Relay —'
  const appVersionTop = document.getElementById('app-version-label')
  if (appVersionTop) appVersionTop.textContent = info.appVersion
  const appVersionTrailing = document.getElementById('app-version-trailing')
  if (appVersionTrailing) appVersionTrailing.textContent = info.appVersion
  const settingsApp = document.getElementById('settings-app-version')
  const settingsRelay = document.getElementById('settings-relay-version')
  const footer = document.getElementById('settings-footer-version')
  if (settingsApp) settingsApp.textContent = appLine
  if (settingsRelay) settingsRelay.textContent = relayLine
  if (footer) footer.textContent = `${productName} ${appLine} · ${relayLine}`
}

async function populateGpuSelect(maka: MakaBridge, selected: string): Promise<void> {
  const select = document.getElementById('set-gpu-pref') as HTMLSelectElement
  const options = await maka.listGpuOptions()
  select.innerHTML = ''
  for (const opt of options) {
    const el = document.createElement('option')
    el.value = opt.id
    el.textContent = opt.label
    select.appendChild(el)
  }
  if (options.some((o) => o.id === selected)) {
    select.value = selected
  } else {
    select.value = 'default'
  }
}

export function initSettingsView(maka: MakaBridge, hooks: SettingsViewHooks): {
  open: () => Promise<void>
  refreshVersions: () => Promise<void>
} {
  const root = document.getElementById('settings-view') as HTMLElement

  for (const btn of root.querySelectorAll<HTMLButtonElement>('.settings-tab')) {
    btn.addEventListener('click', () => {
      const tab = btn.dataset.settingsTab
      if (!tab || !isSettingsTabId(tab)) return
      setActiveSettingsTab(root, tab)
      void maka.setSettings({ settingsActiveTab: tab })
    })
  }

  const persistCheckbox = (id: string, key: keyof AppSettings) => {
    const el = document.getElementById(id) as HTMLInputElement
    el.addEventListener('change', () => {
      void maka.setSettings({ [key]: el.checked } as Partial<AppSettings>).then((s) => {
        if (key === 'labMode') hooks.onLabModeChange(s.labMode)
      })
    })
  }

  persistCheckbox('set-tray-live', 'minimizeToTrayWhileLive')
  persistCheckbox('set-lab-mode', 'labMode')
  persistCheckbox('set-auto-update', 'autoCheckUpdatesOnStartup')
  persistCheckbox('set-adaptive-encode', 'adaptiveEncode')
  document.getElementById('set-adaptive-encode')!.addEventListener('change', (event) => {
    hooks.onAdaptiveEncodeChange((event.target as HTMLInputElement).checked)
  })

  document.getElementById('set-encode-profile')!.addEventListener('change', (event) => {
    const value = (event.target as HTMLSelectElement).value as AppSettings['bitrateProfile']
    void maka.setSettings({ bitrateProfile: value }).then(() => {
      hooks.onEncodeProfileChange(value)
    })
  })

  for (const id of ['set-mic-bitrate', 'set-desktop-bitrate'] as const) {
    document.getElementById(id)!.addEventListener('change', (event) => {
      const kbps = Number((event.target as HTMLSelectElement).value)
      const patch =
        id === 'set-mic-bitrate'
          ? { audioMicBitrateKbps: kbps }
          : { audioDesktopBitrateKbps: kbps }
      void maka.setSettings(patch).then(() => hooks.onRelayStudioSettingsChange())
    })
  }

  document.getElementById('set-video-encoder')!.addEventListener('change', (event) => {
    const value = (event.target as HTMLSelectElement)
      .value as AppSettings['videoEncoderPreference']
    void maka.setSettings({ videoEncoderPreference: value }).then(() => hooks.onRelayStudioSettingsChange())
  })

  document.getElementById('set-gpu-pref')!.addEventListener('change', (event) => {
    const value = (event.target as HTMLSelectElement).value as AppSettings['gpuPreference']
    void maka.setSettings({ gpuPreference: value }).then(() => hooks.onRelayStudioSettingsChange())
  })

  document.getElementById('btn-pick-recording-folder')!.addEventListener('click', () => {
    void maka.pickRecordingFolder().then((result) => {
      if (result.canceled) return
      void maka.setSettings({ recordingSaveFolder: result.path }).then((s) => {
        const folderInput = document.getElementById('set-recording-folder') as HTMLInputElement
        folderInput.value = s.recordingSaveFolder
        hooks.onRecordingFolderChange(s.recordingSaveFolder)
      })
    })
  })

  document.getElementById('btn-replay-setup')!.addEventListener('click', () => {
    hooks.onReplaySetup()
  })
  document.getElementById('btn-replay-tour')!.addEventListener('click', () => {
    hooks.onReplayTour()
  })
  document.getElementById('btn-check-updates')!.addEventListener('click', () => {
    hooks.onCheckUpdates()
  })

  return {
    open: async () => {
      const s = await maka.getSettings()
      applySettingsToForm(s)
      await populateGpuSelect(maka, s.gpuPreference)
      await refreshVersionLabels(maka)
      root.hidden = false
      const tabFromDom = root.dataset.settingsTab || 'general'
      setActiveSettingsTab(root, isSettingsTabId(tabFromDom) ? tabFromDom : 'general')
    },
    refreshVersions: () => refreshVersionLabels(maka),
  }
}
