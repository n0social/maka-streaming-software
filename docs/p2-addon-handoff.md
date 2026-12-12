# P2 — Addon host (Maka Studio Light)

Handoff for **addon marketplace + host** parity between shipping **Electron v2.8.3** and **MakaLight** (`desktop-wails`). Scope: document stub behavior, confirm baseline UX has **no visible addon/marketplace UI**, and record IPC/bridge mapping for a future port sprint.

Related: [makalight-port-status.md](./makalight-port-status.md) §8, [makalight-ipc-gaps.md](./makalight-ipc-gaps.md), [ADDON-API.md](./ADDON-API.md), [UPGRADE-PATHWAY.md](../UPGRADE-PATHWAY.md) (Streamlabs deferred addon).

---

## Baseline product decision (Electron v2.8.3)

| Item | State |
|------|--------|
| Release | [v2.8.3](https://github.com/n0social/maka-streaming-software/releases/tag/v2.8.3) — README states marketplace is **out of this build** |
| Marketplace hide commit | `342c028` — *Hold the addon marketplace out of the first studio build* |
| Sidebar + modal DOM | Wrapped in HTML comments in `src/renderer/app.html` |
| JS wiring | `initMarketplace` import and call **commented** in `src/renderer/app.ts` |
| Onboarding | `id: 'addons'` tour step **commented** in `src/renderer/onboarding.ts` |
| Main process | `addon-host`, marketplace feed, and `addons:*` IPC **remain implemented** for a later build |
| CI guard | `npm run test:studio-wiring` strips HTML comments and asserts no `btn-open-marketplace` / `Addon Marketplace` in **visible** studio markup |

**MakaLight** ships the same renderer bundle after `npm run makalight:bundle`; marketplace markup stays commented. Addon **backend** on Go is intentionally **stubbed** until the UI is re-enabled.

---

## Visible addon UI audit (must stay hidden)

| Surface | Location | Visible in baseline? |
|---------|----------|----------------------|
| Addon Marketplace sidebar block | `app.html` | **No** (HTML comment) |
| `marketplace-dialog` | `app.html` | **No** (HTML comment) |
| `initMarketplace` | `app.ts` | **No** (commented) |
| Addons onboarding step | `onboarding.ts` | **No** (commented) |
| `#addon-panels` webviews / actions | `app.html` → `.studio-legacy-host` | **No** (`hidden` + `aria-hidden="true"`) |
| Settings tabs | `settings-view.ts` | **No** addon-specific tab |
| `.marketplace-*` CSS | `app.css` | Present but **no live DOM nodes** |

`renderAddonPanels()` still runs at startup and may set “No addons loaded.” on `#addon-panels` inside the hidden legacy host — **not user-visible**.

With Go stubs, `listAddonPanels()` is always `[]`, so no webviews or sidebar action buttons appear even if legacy host were shown.

---

## Bridge ↔ Electron IPC ↔ Go stub

Renderer talks only through `window.maka` (`src/preload/index.ts` → `desktop-wails/frontend/maka-bridge.js` → `App` methods). Channel names differ on Electron; **bridge method names** are what parity scripts check (`npm run verify:makalight-parity`).

### Exposed on `MakaBridge` (addon-related)

| `window.maka` method | Electron `ipcMain` | Go (`app_stubs.go`) | Baseline UX impact |
|----------------------|-------------------|---------------------|-------------------|
| `listAddonPanels` | `addons:list-panels` | `[]` | No panels |
| `listMarketplace` | `addons:list-marketplace` | `[]` | N/A (UI off) |
| `refreshMarketplace` | `addons:refresh-marketplace` | no-op | N/A |
| `installAddon` | `addons:install` | `error` nil | N/A |
| `uninstallAddon` | `addons:uninstall` | `error` nil | N/A |
| `setAddonEnabled` | `addons:set-enabled` | `error` nil | N/A |
| `reloadAddons` | `addons:reload` | `[]` (see note) | N/A |
| `getAddonPreloadPath` | `addons:get-preload-path` | `""` | No webviews |
| `getAddonSettings` | `addons:get-settings` | `{}` | Backup/custom RTMP **mirror** in addon store not read; **studio** `settings.json` still used |
| `setAddonSettings` | `addons:set-settings` | returns `partial` map (not `{ ok, message }`) | `persistBackupIngest` does not check `ok`; addon-only saves are no-ops on disk |
| `dispatchAddonLiveEvent` | `addons:dispatch-live-event` | `[]` | Go-live still works; Discord webhook addons do not fire on MakaLight |
| `runAddonAction` | `addons:run-action` | `{ ok: false }` | No declarative actions |
| `onAddonStudioToast` | `addon-runtime:studio-toast` event | **never emitted** | Harmless |

**Shape notes for a future port**

- Electron `installAddon` / `uninstallAddon` / `setAddonEnabled` / `setAddonSettings` return `AddonInstallResult` (`{ ok, message? }`). Go stubs use `error` or raw maps — tighten when marketplace is wired.
- `reloadAddons`: Electron `boolean`; stub returns empty slice (truthy in JS if ever called).
- `dispatchAddonLiveEvent` on Electron validates `live.start` / `live.end` and fans out to `addonHost` + `addonRuntime.broadcastLiveEvent`; stub skips all of that.

### Electron-only: `addon-runtime:*` (not on `MakaBridge`)

Invoked from **addon webview** preload (`src/preload/addon-bridge.ts`), not from the main studio bundle:

| IPC | Purpose |
|-----|---------|
| `addon-runtime:get-info` | Manifest info in sandbox |
| `addon-runtime:toast` | Studio hint + `addon-runtime:studio-toast` |
| `addon-runtime:fetch` | HTTPS from main (permission-gated) |
| `addon-runtime:get-settings` / `set-settings` | Per-addon JSON on disk |
| `addon-runtime:open-external` | System browser |
| `addon-runtime:phone-pair:*` | Phone cam addon LAN pairing |

MakaLight has **no** `maka-addon://` protocol handler or sandbox webview host yet; these routes are **out of scope** until addon panels ship.

### Preview mock (Linux UI screenshots)

`scripts/makalight-preview-server.mjs` embeds `ListAddonPanels: () => []` in the bridge mock — same empty-panel behavior as Go stubs.

---

## Renderer paths that still call addon APIs (with stubs)

| Call site | Behavior on MakaLight |
|-----------|------------------------|
| `persistBackupIngest` / `persistCustomRtmpSettings` | Writes studio settings via `setSettings`; `setAddonSettings` does not persist — **studio fields are sufficient** for backup/custom RTMP in settings UI |
| `loadDestinations` | Merges `getAddonSettings('com.maka.custom-rtmp')` with studio; empty addon snapshot → studio-only |
| `dispatchAddonLiveEvents` on go-live / end | Wrapped in try/catch; empty results — **non-fatal** |
| `renderAddonPanels` | Empty list → hint in hidden legacy host |

No user-facing regression while marketplace UI stays off.

---

## Deferred: Streamlabs / StreamElements (marketplace addon)

Documented in [UPGRADE-PATHWAY.md](../UPGRADE-PATHWAY.md) § *Deferred: Streamlabs and StreamElements* (also noted on branch `cursor/streamlabs-addon-note-c0c7`):

- **Not** a built-in integration.
- Future **curated marketplace** addon: creator pastes alert-box HTTPS URL; addon renders notification slot (`scene.overlay` + embed), same model as OBS browser source.
- Catalog today: `src/shared/marketplace-catalog.ts` + optional `site/marketplace.json` — **no** Streamlabs catalog entry until the addon is implemented and validated (`npm run verify:addons`).

---

## When to port the real addon host

1. Uncomment marketplace block + `marketplace-dialog` in `src/renderer/app.html`.
2. Re-enable `initMarketplace` in `src/renderer/app.ts` and addons onboarding step.
3. Re-run `npm run test:studio-wiring` — tests will need updating if marketplace is intentionally visible.
4. Port Go (suggested order):
   - Manifest load + `%AppData%/Maka/addons` (mirror `src/main/addon-state.ts`, `addon-settings.ts`)
   - Marketplace catalog merge (`marketplace-feed.ts`, bundled catalog)
   - `ListAddonPanels`, `RunAddonAction`, `DispatchAddonLiveEvent`
   - `maka-addon://` + WebView2 sandbox + `addon-runtime:*` equivalent (or embedded runtime)
5. Windows-only features gated on addons (`device.phone-pair`, Discord webhook live hooks) follow host port.

Until then, **stubs in `desktop-wails/app_stubs.go` are the correct baseline** — they match “no marketplace” UX on Electron v2.8.3.

---

## Verification (this handoff)

```bash
npm run test:studio-wiring          # marketplace not in visible HTML
cd desktop-wails && go test ./...   # stub compile
npm run makalight:bundle && npm run verify:makalight-parity  # bridge keys include all addon methods
```

**Result:** wiring test **pass**; Go tests **pass**; no code changes required for P2 closure beyond documentation cross-links.

---

## Decision

| Question | Answer |
|----------|--------|
| Port addon host now? | **No** — gated on marketplace UI |
| Change Go stubs now? | **No** — optional shape tweaks (`SetAddonSettings` → `{ ok: true }`) only when enabling marketplace |
| PR needed? | **Docs only** unless product re-enables marketplace UI |