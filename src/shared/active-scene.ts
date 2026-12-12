import { type CustomScene, isCustomSceneId } from './custom-scenes.ts'

export const DEFAULT_ACTIVE_SCENE = 'gaming-cam'

/** Built-in sidebar / template ids (keep in sync with `SCENE_TEMPLATES`). */
const BUILTIN_SCENE_IDS = new Set([
  'gaming-cam',
  'desk-only',
  'browse-showcase',
  'starting-soon',
  'intermission',
  'ending',
])

export function isPersistableSceneId(id: string): boolean {
  return BUILTIN_SCENE_IDS.has(id) || isCustomSceneId(id)
}

export function isKnownSceneId(id: string, customScenes: readonly CustomScene[]): boolean {
  if (BUILTIN_SCENE_IDS.has(id)) return true
  if (isCustomSceneId(id) && customScenes.some((s) => s.id === id)) return true
  return false
}

/** Resolve persisted `activeScene` after `customScenes` are loaded. */
export function coerceActiveScene(raw: unknown, customScenes: readonly CustomScene[]): string {
  if (typeof raw !== 'string') return DEFAULT_ACTIVE_SCENE
  const id = raw.trim()
  if (!id || !isKnownSceneId(id, customScenes)) return DEFAULT_ACTIVE_SCENE
  return id
}