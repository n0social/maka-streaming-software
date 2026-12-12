# P0 program frame + stream info — debug handoff

**Slice:** readme-hero center program pill + right-sidebar Stream Info placeholders.  
**Product:** **MakaLight** (`makalight:preview`) — not Electron.  
**Branch:** `cursor/makalight-program-stream-7759` (base: `cursor/makalight-hero-parity-slice-c0c7`).

## Acceptance

1. `#program-label`: **Program • Live Output** (gold dot, gold “Live Output” on dark pill).
2. `.program` gold inset frame on cream chrome (empty capture OK).
3. Offline + empty `streamTitle`/`streamCategory` → hero copy:
   - `Epic Fantasy Raids & Chill` / `Fantasy Games` / WoW thumb (`data-placeholder="1"`).
4. Saved wizard/settings meta replaces placeholders.
5. `npm run test:studio-wiring` passes.

## Key files

| File | Role |
| --- | --- |
| `src/shared/readme-hero-parity.ts` | Hero strings + `readmeHeroStreamTitle/Category` |
| `src/renderer/app.html` | `#program-label` markup |
| `src/renderer/app.css` | Pill, frame, placeholder styling |
| `src/renderer/app.ts` | `syncStreamInfoFields`, `isMakaLightShell` |
| `scripts/makalight-preview-server.mjs` | CSP-safe `preview-bridge-mock.js` |
| `scripts/makalight-capture-current.mjs` | Playwright capture (3rd arg = program+stream clip) |

## Verify

```bash
git checkout cursor/makalight-program-stream-7759
npm run makalight:bundle
npm run test:studio-wiring
npm run makalight:preview   # separate terminal
node scripts/makalight-capture-current.mjs \
  /opt/cursor/artifacts/makalight-current-studio.png \
  '' \
  /opt/cursor/artifacts/makalight-light-program-stream.png
```

Compare `makalight-light-program-stream.png` to `docs/readme-hero.png`.

## Not in slice

- Composed gameplay + PiP in program (capture-dependent).
- Live pill + viewer count while idle.
- Full top-bar hero parity (help/center title) — see hero-parity slice.