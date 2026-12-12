/** Which studio bridge surfaces are implemented on this host (Electron vs MakaLight stubs). */

export type StudioPortFlags = {
  virtualCamera: boolean
  phonePair: boolean
  autoUpdate: boolean
  minimizeToTrayWhileLive: boolean
}

export function normalizeStudioPortFlags(raw: unknown): StudioPortFlags {
  const o = raw && typeof raw === 'object' ? (raw as Record<string, unknown>) : {}
  const bool = (key: keyof StudioPortFlags, fallback: boolean) =>
    typeof o[key] === 'boolean' ? (o[key] as boolean) : fallback

  return {
    virtualCamera: bool('virtualCamera', true),
    phonePair: bool('phonePair', true),
    autoUpdate: bool('autoUpdate', true),
    minimizeToTrayWhileLive: bool('minimizeToTrayWhileLive', true),
  }
}
