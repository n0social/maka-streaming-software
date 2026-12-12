#!/usr/bin/env bash
set -euo pipefail
cd /workspace
git checkout -f cursor/makalight-program-stream-7759

cat > src/shared/readme-hero-parity.ts <<'EOF'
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
EOF

python3 scripts/_patch_program_stream.py

if ! grep -q 'P0 — Program frame' docs/studio-redesign-handoff.md; then
  perl -0pi -e 's/## Next session/## P0 — Program frame + stream info (MakaLight \/ shared renderer)\n\nSee `docs\/p0-program-handoff.md`.\n\n## Next session/s' docs/studio-redesign-handoff.md
fi

cat > docs/p0-program-handoff.md <<'EOF'
# P0 program frame + stream info — debug handoff

Use **MakaLight** (`makalight:preview`), not Electron, for this slice.

See `docs/studio-redesign-handoff.md` and `src/shared/readme-hero-parity.ts`.
EOF

git add src/shared/readme-hero-parity.ts src/renderer/app.html src/renderer/app.css src/renderer/app.ts scripts/studio-wiring.test.ts docs/
git commit -m "feat(makalight): readme-hero program pill and stream info placeholders" || true
git push -u origin cursor/makalight-program-stream-7759