import { existsSync, mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import { app } from 'electron'
import type { EncodeProfileId } from '../shared/stream-encode-profiles'
import { coerceActiveScene, DEFAULT_ACTIVE_SCENE } from '../shared/active-scene'
import { coerceCustomScenes, type CustomScene } from '../shared/custom-scenes'
import { isSceneImageStorageKey } from '../shared/scene-images'
import {
  DEFAULT_STREAM_DESTINATIONS,
  type StreamDestinationSettings,
  coerceStreamDestinations,
} from '../shared/stream-destination-settings'
import { coerceSettings, isValidTabId, sanitizeSavedTabs } from './security'

export type StreamPlatformPreference = 'twitch' | 'youtube' | 'none'

export type VideoEncoderPreference = 'system' | 'hardware' | 'software'

export type GpuPreference = 'default' | 'discrete' | 'integrated' | `gpu-${string}`

export const SETTINGS_TAB_IDS = [
  'general',
  'streaming',
  'audio',
  'video',
  'recording',
  'help',
] as const

export type SettingsTabId = (typeof SETTINGS_TAB_IDS)[number]

export type AppSettings = {
  bitrateProfile: EncodeProfileId
  /** While live, step the encode ladder down when drops, RTT, or under-bitrate persist. */
  adaptiveEncode: boolean
  /** Studio-only shell; legacy `browse` values in old files are ignored on load. */
  startupMode: 'studio'
  minimizeToTrayWhileLive: boolean
  labMode: boolean
  autoCheckUpdatesOnStartup: boolean
  recordingSaveFolder: string
  /** Last selected tab in full-page Settings mode. */
  settingsActiveTab: SettingsTabId
  lastStreamPlatform: StreamPlatformPreference
  streamTitle: string
  streamCategory: string
  /** YouTube live description. Twitch does not take one. */
  streamDescription: string
  /** Twitch login or YouTube live video id. Chat and alerts follow this. */
  streamChannel: string
  /** Saved from the Twitch button. Go Live fills the Twitch chat field from this. */
  streamTwitchChatLink: string
  /** Saved from the YouTube button. Go Live fills the YouTube chat field from this. */
  streamYoutubeChatLink: string
  streamAlertBoxUrl: string
  /** Chat and in-stream alerts follow streamChannel when this is on. */
  streamIncludeChat: boolean
  preferredMicDeviceId: string
  /** Windows loopback output device (audiooutput); empty = default playback device. */
  preferredDesktopAudioOutputDeviceId: string
  audioMicBitrateKbps: number
  audioDesktopBitrateKbps: number
  videoEncoderPreference: VideoEncoderPreference
  gpuPreference: GpuPreference
  onboardingComplete: boolean
  setupWizardComplete: boolean
  /** Absolute paths to PNG/JPG scene backgrounds keyed by scene template id. */
  sceneImages: Partial<Record<string, string>>
  /** User-defined scenes (max three); ids `custom-1` … `custom-3`. */
  customScenes: CustomScene[]
  /** Last selected scene template id (built-in or `custom-*`). */
  activeScene: string
  /** Twitch/YouTube enable flags and stream keys saved from the stats bar dialog. */
  streamDestinations: StreamDestinationSettings
  /** Failover RTMP target. Used when primary ingest fails. Empty string clears. */
  backupRtmpUrl: string
  backupRtmpKey: string
  /** OAuth tokens for relay 0.1.1 platform metadata (RAM + settings file; user-provided). */
  twitchUserToken: string
  twitchClientId: string
  youtubeUserToken: string
}

export type SavedBrowseTab = {
  id: string
  title: string
  url: string
  pinned?: boolean
}

export type SessionState = {
  tabs: SavedBrowseTab[]
  activeTabId: string | null
}

const DEFAULT_SETTINGS: AppSettings = {
  bitrateProfile: '720p30',
  adaptiveEncode: true,
  startupMode: 'studio',
  minimizeToTrayWhileLive: true,
  labMode: false,
  autoCheckUpdatesOnStartup: true,
  recordingSaveFolder: '',
  settingsActiveTab: 'general',
  lastStreamPlatform: 'none',
  streamTitle: '',
  streamCategory: '',
  streamDescription: '',
  twitchUserToken: '',
  twitchClientId: '',
  youtubeUserToken: '',
  streamChannel: '',
  streamTwitchChatLink: '',
  streamYoutubeChatLink: '',
  streamAlertBoxUrl: '',
  streamIncludeChat: false,
  preferredMicDeviceId: '',
  preferredDesktopAudioOutputDeviceId: '',
  audioMicBitrateKbps: 160,
  audioDesktopBitrateKbps: 160,
  videoEncoderPreference: 'system',
  gpuPreference: 'default',
  onboardingComplete: false,
  setupWizardComplete: false,
  sceneImages: {},
  customScenes: [],
  activeScene: DEFAULT_ACTIVE_SCENE,
  streamDestinations: { ...DEFAULT_STREAM_DESTINATIONS },
  backupRtmpUrl: '',
  backupRtmpKey: '',
}

function storeDir(): string {
  const dir = join(app.getPath('userData'), 'store')
  mkdirSync(dir, { recursive: true })
  return dir
}

function readJson<T>(name: string, fallback: T): T {
  const path = join(storeDir(), name)
  if (!existsSync(path)) return fallback
  try {
    return { ...fallback, ...(JSON.parse(readFileSync(path, 'utf8')) as T) }
  } catch {
    return fallback
  }
}

function writeJson(name: string, value: unknown): void {
  writeFileSync(join(storeDir(), name), `${JSON.stringify(value, null, 2)}\n`, 'utf8')
}

export function loadSettings(): AppSettings {
  const raw = readJson<Partial<AppSettings>>('settings.json', {})
  const coerced = coerceSettings(raw)
  const customScenes = coerced.customScenes ?? DEFAULT_SETTINGS.customScenes
  const activeScene = coerceActiveScene(coerced.activeScene ?? raw.activeScene, customScenes)
  return { ...DEFAULT_SETTINGS, ...coerced, customScenes, activeScene }
}

export function saveSettings(partial: Partial<AppSettings>): AppSettings {
  const prev = loadSettings()
  let sceneImages = { ...prev.sceneImages }
  if (partial.sceneImages) {
    for (const [key, value] of Object.entries(partial.sceneImages)) {
      if (!isSceneImageStorageKey(key)) continue
      if (!value) delete sceneImages[key]
      else sceneImages[key] = value
    }
  }
  let customScenes = prev.customScenes
  if (partial.customScenes) {
    customScenes = coerceCustomScenes(partial.customScenes)
  }
  let streamDestinations = prev.streamDestinations
  if (partial.streamDestinations !== undefined) {
    streamDestinations = coerceStreamDestinations(partial.streamDestinations)
  }
  const next = { ...prev, ...partial, sceneImages, customScenes, streamDestinations }
  writeJson('settings.json', next)
  return next
}

export function loadSession(): SessionState {
  const raw = readJson<SessionState>('browse-session.json', { tabs: [], activeTabId: null })
  const tabs = sanitizeSavedTabs(Array.isArray(raw.tabs) ? raw.tabs : [])
  let activeTabId = isValidTabId(raw.activeTabId) ? raw.activeTabId : null
  if (activeTabId && !tabs.some((t) => t.id === activeTabId)) {
    activeTabId = tabs[0]?.id ?? null
  }
  return { tabs, activeTabId }
}

export function saveSession(session: SessionState): void {
  writeJson('browse-session.json', session)
}
