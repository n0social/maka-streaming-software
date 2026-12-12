export const README_HERO_PROGRAM_LABEL = { kicker: 'Program', mode: 'Live Output' } as const
export const README_HERO_STREAM_INFO = {
  title: 'Epic Fantasy Raids & Chill',
  category: 'Fantasy Games',
  thumbImage: 'assets/games/world-of-warcraft.jpg',
} as const
export function readmeHeroStreamTitle(savedTitle: string): { text: string; placeholder: boolean } {
  const trimmed = savedTitle.trim()
  if (trimmed) return { text: trimmed, placeholder: false }
  return { text: README_HERO_STREAM_INFO.title, placeholder: true }
}
export function readmeHeroStreamCategory(savedCategory: string): { text: string; placeholder: boolean } {
  const trimmed = savedCategory.trim()
  if (trimmed) return { text: trimmed, placeholder: false }
  return { text: README_HERO_STREAM_INFO.category, placeholder: true }
}
