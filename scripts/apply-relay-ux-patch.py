#!/usr/bin/env python3
"""One-shot relay UX patch for cursor/makalight-relay-ux-c0c7."""
from pathlib import Path

def main() -> None:
    Path("desktop-wails/internal/relay/verify_hints.go").write_text(
        Path(__file__).with_name("relay-ux-verify_hints.go.snippet").read_text()
        if Path(__file__).with_name("relay-ux-verify_hints.go.snippet").exists()
        else _VERIFY_HINTS
    )
    Path("desktop-wails/internal/relay/verify_hints_test.go").write_text(_VERIFY_HINTS_TEST)
    Path("src/shared/relay-verify.ts").write_text(_RELAY_VERIFY_TS)
    Path("scripts/relay-verify.test.mjs").write_text(_RELAY_VERIFY_TEST)
    Path("docs/known-errors.md").write_text(_KNOWN_ERRORS)
    _patch_app_relay()
    _patch_preload()
    _patch_app_ts()
    _patch_wizard()
    _patch_docs()
    _patch_package()
    _patch_studio_wiring()
    print("relay-ux patch applied")

_VERIFY_HINTS = r'''package relay

import "strings"

func VerifyHint(name string, ok bool, detail string) string {
	if ok {
		return ""
	}
	d := strings.ToLower(detail)
	switch name {
	case "relay-entry", "relay-binary":
		return "Reinstall MakaLight-amd64-installer.exe so the relay folder sits beside MakaLight.exe, or use Settings → Reveal relay folder to confirm layout."
	case "relay-node":
		return "Reinstall MakaLight — the portable Node runtime (node\\node.exe) must be next to MakaLight.exe."
	case "relay-lifecycle":
		if strings.Contains(d, "not found") {
			return VerifyHint("relay-entry", false, detail)
		}
		if strings.Contains(d, "node") {
			return VerifyHint("relay-node", false, detail)
		}
		return "Wait ~20s for the relay chip to show Ready, or press Start relay. If it stays stuck, run Verify in Diagnostics and quit/reopen Maka."
	case "relay-health":
		if strings.Contains(d, "relaytoken missing") {
			return "Relay responded but did not return relayToken — quit Maka, end any stray node.exe relay children, then reopen."
		}
		if strings.Contains(d, "econnrefused") || strings.Contains(d, "connection refused") {
			return "Nothing is listening on 127.0.0.1:38473 — wait for Ready or press Start relay."
		}
		return "Confirm GET http://127.0.0.1:38473/health returns JSON with relayToken (firewall should allow localhost)."
	case "relay-port":
		if strings.Contains(d, "held by") || strings.Contains(d, "already listening") {
			return "Port 38473 is in use — quit other Maka/Electron installs, end orphan relay PIDs in Task Manager, then reopen MakaLight."
		}
		return "Free port 38473 (close old Maka) and start relay again."
	case "relay-restarts":
		return "Auto-recovery used all 30 restarts — fully quit MakaLight (not just minimize) and reopen before going live."
	case "relay-orphans":
		return "End stray MAKArelay / TabcastRelay / node relay children in Task Manager, then reopen MakaLight."
	case "studio-window":
		return "Studio window is not available to verify — reopen Maka from the desktop shortcut."
	default:
		return ""
	}
}

func VerifySummary(checks []VerifyCheck) string {
	if VerifyChecksOK(checks) {
		return "Relay and studio checks passed."
	}
	for _, c := range checks {
		if c.Ok {
			continue
		}
		if hint := VerifyHint(c.Name, false, c.Detail); hint != "" {
			return hint
		}
	}
	return "One or more relay checks failed — expand Diagnostics for details."
}
'''

_VERIFY_HINTS_TEST = '''package relay

import "testing"

func TestVerifyHintPortConflict(t *testing.T) {
	t.Parallel()
	if VerifyHint("relay-port", false, "held") == "" {
		t.Fatal("hint")
	}
}

func TestVerifySummaryPrefersFirstFailure(t *testing.T) {
	t.Parallel()
	if VerifySummary([]VerifyCheck{{Name: "relay-node", Ok: false, Detail: "missing"}}) == "" {
		t.Fatal("summary")
	}
}
'''

_RELAY_VERIFY_TS = '''import type { RelaySnapshot } from './relay-snapshot'

export type VerifyCheckRow = { name: string; ok: boolean; detail: string; hint?: string }
export type VerifyReportShape = { ok: boolean; summary?: string; checks: VerifyCheckRow[] }

const CHECK_LABELS: Record<string, string> = {
  'relay-entry': 'Relay install path',
  'relay-node': 'Node runtime',
  'relay-binary': 'Relay entry file',
  'relay-lifecycle': 'Relay process',
  'relay-health': 'Health endpoint (:38473)',
  'relay-port': 'Port 38473',
  'relay-restarts': 'Recovery budget',
  'relay-orphans': 'Stray relay processes',
  'studio-window': 'Studio window',
}

export function verifyCheckLabel(name: string): string {
  return CHECK_LABELS[name] ?? name
}

export function formatVerifyCheckLine(check: VerifyCheckRow): string {
  const mark = check.ok ? 'OK ' : 'FAIL'
  const label = verifyCheckLabel(check.name)
  const lines = [`${mark}  ${label}`, `      ${check.detail}`]
  if (!check.ok && check.hint?.trim()) lines.push(`      → ${check.hint.trim()}`)
  return lines.join('\\n')
}

export function formatVerifyReport(report: VerifyReportShape): string {
  const lines = report.checks.map((c) => formatVerifyCheckLine(c))
  lines.unshift(report.ok ? 'Verification PASSED' : 'Verification FAILED')
  if (!report.ok) {
    const summary = report.summary?.trim() || firstVerifyHint(report.checks)
    if (summary) lines.splice(1, 0, '', `What to try: ${summary}`)
  }
  return lines.join('\\n')
}

export function firstVerifyHint(checks: VerifyCheckRow[]): string {
  for (const c of checks) {
    if (!c.ok && c.hint?.trim()) return c.hint.trim()
  }
  return ''
}

function relayChecksFailedForLive(checks: VerifyCheckRow[]): VerifyCheckRow[] {
  const critical = new Set(['relay-lifecycle','relay-health','relay-binary','relay-node','relay-port','relay-restarts'])
  return checks.filter((c) => !c.ok && critical.has(c.name))
}

export function relayFailureUserMessage(error: RelaySnapshot['error'], options?: { verify?: VerifyReportShape | null }): string {
  const raw = relayErrorPlain(error)
  if (!raw) {
    const failed = options?.verify ? relayChecksFailedForLive(options.verify.checks) : []
    if (failed.length) {
      return failed[0].hint?.trim() || options?.verify?.summary?.trim() || `${verifyCheckLabel(failed[0].name)} failed — ${failed[0].detail}`
    }
    return 'Local relay is not ready. Wait for the relay chip to show Ready, or run Verify in Diagnostics.'
  }
  const lower = raw.toLowerCase()
  if (lower.includes('not found') && lower.includes('relay')) return 'Relay files missing beside MakaLight.exe — reinstall the MakaLight-amd64 installer.'
  if (lower.includes('node') && lower.includes('not found')) return 'Portable Node (node\\\\node.exe) missing — reinstall MakaLight-amd64-installer.exe.'
  if (lower.includes('econnrefused') || lower.includes('connection refused')) return 'Relay not listening on 127.0.0.1:38473 — wait for Ready or press Start relay.'
  if (lower.includes('recovery budget') || lower.includes('/30')) return 'Relay auto-recovery exhausted — quit Maka completely and reopen.'
  if (raw.length > 220) return raw.slice(0, 217) + '…'
  return raw
}

export function relayErrorPlain(error: RelaySnapshot['error']): string {
  if (error == null || error === '') return ''
  return typeof error === 'string' ? error : String(error)
}
'''

_RELAY_VERIFY_TEST = '''import assert from 'node:assert/strict'
import { formatVerifyReport, verifyCheckLabel } from '../src/shared/relay-verify.ts'
assert.equal(verifyCheckLabel('relay-port'), 'Port 38473')
assert.match(formatVerifyReport({ ok: false, summary: 'fix', checks: [{ name: 'relay-node', ok: false, detail: 'm', hint: 'fix' }] }), /What to try/)
console.log('relay-verify.test.mjs: ok')
'''

_KNOWN_ERRORS = '''# Known user-facing errors (support)

Relay fixes for Verify / studio (marketplace excluded on MakaLight baseline). See `verify_hints.go` and `relay-verify.ts`.

Field checklist: [makalight-port-status.md](./makalight-port-status.md#sky-laptop-relay-validation-checklist-makalight--wails).
'''

def _patch_app_relay() -> None:
    p = Path('desktop-wails/app_relay.go')
    text = p.read_text()
    old = '\tok := relay.VerifyChecksOK(checkRows)\n\toutChecks := make([]map[string]any, len(checkRows))\n\tfor i, c := range checkRows {\n\t\toutChecks[i] = map[string]any{\n\t\t\t"name":   c.Name,\n\t\t\t"ok":     c.Ok,\n\t\t\t"detail": c.Detail,\n\t\t}\n\t}\n\tlevel := diagnostics.Level("info")\n\tmsg := "Verification passed"\n\tif !ok {\n\t\tlevel = diagnostics.Level("warn")\n\t\tmsg = "Verification failed"\n\t}\n\ta.diag.Record(level, "verify", msg, "", map[string]any{"checks": outChecks})\n\n\treturn map[string]any{\n\t\t"ok":          ok,\n\t\t"checks":      outChecks,\n\t\t"snapshot":    snap,\n\t\t"diagnostics": a.diag.Recent(20),\n\t}\n}'
    new = '\tok := relay.VerifyChecksOK(checkRows)\n\tsummary := relay.VerifySummary(checkRows)\n\toutChecks := make([]map[string]any, len(checkRows))\n\tfor i, c := range checkRows {\n\t\trow := map[string]any{\n\t\t\t"name":   c.Name,\n\t\t\t"ok":     c.Ok,\n\t\t\t"detail": c.Detail,\n\t\t}\n\t\tif hint := relay.VerifyHint(c.Name, c.Ok, c.Detail); hint != "" {\n\t\t\trow["hint"] = hint\n\t\t}\n\t\toutChecks[i] = row\n\t}\n\tlevel := diagnostics.Level("info")\n\tmsg := "Verification passed"\n\tif !ok {\n\t\tlevel = diagnostics.Level("warn")\n\t\tmsg = "Verification failed"\n\t}\n\ta.diag.Record(level, "verify", msg, "", map[string]any{"checks": outChecks, "summary": summary})\n\n\treturn map[string]any{\n\t\t"ok":          ok,\n\t\t"summary":     summary,\n\t\t"checks":      outChecks,\n\t\t"snapshot":    snap,\n\t\t"diagnostics": a.diag.Recent(20),\n\t}\n}'
    if old not in text:
        raise SystemExit('app_relay: expected block missing')
    p.write_text(text.replace(old, new, 1))

def _patch_preload() -> None:
    p = Path('src/preload/index.ts')
    t = p.read_text()
    t = t.replace(
        'export type VerifyReport = {\n  ok: boolean\n  checks: Array<{ name: string; ok: boolean; detail: string }>\n  snapshot: RelaySnapshot\n  diagnostics: DiagEvent[]\n}',
        'export type VerifyReport = {\n  ok: boolean\n  summary?: string\n  checks: Array<{ name: string; ok: boolean; detail: string; hint?: string }>\n  snapshot: RelaySnapshot\n  diagnostics: DiagEvent[]\n}',
    )
    p.write_text(t)

def _patch_app_ts() -> None:
    p = Path('src/renderer/app.ts')
    t = p.read_text()
    if "from '../shared/relay-verify'" not in t:
        t = t.replace(
            "import type { RelaySnapshot } from '../shared/relay-snapshot'",
            "import type { RelaySnapshot } from '../shared/relay-snapshot'\nimport {\n  formatVerifyReport,\n  relayErrorPlain,\n  relayFailureUserMessage,\n} from '../shared/relay-verify'",
            1,
        )
    t = t.replace(
        "function relayErrorPlain(error: RelaySnapshot['error']): string {\n  if (error == null || error === '') return ''\n  return typeof error === 'string' ? error : String(error)\n}\n\nfunction relayChipLabel",
        'function relayChipLabel',
        1,
    )
    t = t.replace('relayError.textContent = relayErrorPlain(snapshot.error)', 'relayError.textContent = relayFailureUserMessage(snapshot.error)', 1)
    t = t.replace(
        "  if (!snapshot.health) {\n    throw new Error(\n      snapshot.error ??\n        'MAKArelay did not respond. Open Settings or restart the app, then confirm the relay chip shows Ready.',\n    )\n  }",
        "  if (!snapshot.health) {\n    const report = await window.maka.verifySystem()\n    throw new Error(\n      relayFailureUserMessage(snapshot.error, { verify: report }) ||\n        'Local relay did not respond on 127.0.0.1:38473 — wait for Ready on the relay chip or run Verify in Diagnostics.',\n    )\n  }",
        1,
    )
    t = t.replace(
        "  if (!snapshot.health || !(await pingRelayHealth())) {\n    throw new Error(\n      snapshot.error ??\n        'MAKArelay is not reachable at 127.0.0.1:38473. Wait for Ready on the relay chip or press Start relay.',\n    )\n  }",
        "  if (!snapshot.health || !(await pingRelayHealth())) {\n    const report = await window.maka.verifySystem()\n    throw new Error(\n      relayFailureUserMessage(snapshot.error, { verify: report }) ||\n        'Local relay is not reachable at 127.0.0.1:38473 — wait for Ready or press Start relay.',\n    )\n  }",
        1,
    )
    old = "  const report = await window.maka.verifySystem()\n  const lines = report.checks.map((c) => `${c.ok ? 'OK ' : 'FAIL'}  ${c.name} — ${c.detail}`)\n  lines.unshift(report.ok ? 'Verification PASSED' : 'Verification FAILED')\n  lines.push('', 'Recent diagnostics:', formatDiag(report.diagnostics))\n  diagDrawer.textContent = lines.join('\\n')\n  diagDrawer.dataset.fail = report.ok ? '0' : '1'\n  if (!report.ok) {\n    setDestError('System verification failed — see Diagnostics.')\n  }"
    new = "  const report = await window.maka.verifySystem()\n  const block = formatVerifyReport(report)\n  diagDrawer.textContent = `${block}\\n\\nRecent diagnostics:\\n${formatDiag(report.diagnostics)}`\n  diagDrawer.dataset.fail = report.ok ? '0' : '1'\n  if (!report.ok) {\n    const summary =\n      report.summary?.trim() ||\n      report.checks.find((c) => !c.ok && c.hint)?.hint?.trim() ||\n      'System verification failed — see Diagnostics.'\n    setDestError(summary)\n  } else {\n    setDestError(null)\n  }"
    if old not in t:
        raise SystemExit('runVerification block missing')
    p.write_text(t.replace(old, new, 1))

def _patch_wizard() -> None:
    p = Path('src/renderer/onboarding-wizard.ts')
    t = p.read_text()
    if 'relay-verify' not in t:
        t = "import { firstVerifyHint, verifyCheckLabel } from '../shared/relay-verify'\n\n" + t
    old = "    const relayCheck = report.checks.find((c) => c.name === 'relay-lifecycle')\n    const healthCheck = report.checks.find((c) => c.name === 'relay-health')\n    const binaryCheck = report.checks.find((c) => c.name === 'relay-binary')\n\n    this.relayOk = Boolean(relayCheck?.ok && healthCheck?.ok && binaryCheck?.ok)\n\n    if (this.relayOk) {\n      const version = snapshot.health?.version ? ` v${snapshot.health.version}` : ''\n      statusEl.textContent = `Relay online${version} — health endpoint OK`\n      statusEl.dataset.state = 'ok'\n      nextBtn.disabled = false\n      nextBtn.textContent = 'Next'\n      return\n    }\n\n    const lines = report.checks.map((c) => `${c.ok ? '✓' : '✗'} ${c.name}: ${c.detail}`)\n    statusEl.textContent = lines.join('\\n')\n    statusEl.dataset.state = 'fail'\n    bodyEl.textContent =\n      'The relay starts with Maka and stops when you close the app. It is not ready yet. Check again in a moment.'\n    nextBtn.disabled = false\n    nextBtn.textContent = 'Check relay'"
    new = "    const relayCheck = report.checks.find((c) => c.name === 'relay-lifecycle')\n    const healthCheck = report.checks.find((c) => c.name === 'relay-health')\n    const binaryCheck = report.checks.find((c) => c.name === 'relay-binary')\n    const portCheck = report.checks.find((c) => c.name === 'relay-port')\n    const nodeCheck = report.checks.find((c) => c.name === 'relay-node')\n\n    this.relayOk = Boolean(\n      relayCheck?.ok &&\n        healthCheck?.ok &&\n        binaryCheck?.ok &&\n        portCheck?.ok !== false &&\n        nodeCheck?.ok !== false,\n    )\n\n    if (this.relayOk) {\n      const version = snapshot.health?.version ? ` v${snapshot.health.version}` : ''\n      statusEl.textContent = `Relay online${version} — health endpoint OK`\n      statusEl.dataset.state = 'ok'\n      nextBtn.disabled = false\n      nextBtn.textContent = 'Next'\n      return\n    }\n\n    const lines = report.checks.map((c) => {\n      const short = `${c.ok ? '✓' : '✗'} ${verifyCheckLabel(c.name)}: ${c.detail}`\n      if (!c.ok && c.hint?.trim()) return `${short}\\n   → ${c.hint.trim()}`\n      return short\n    })\n    statusEl.textContent = lines.join('\\n')\n    statusEl.dataset.state = 'fail'\n    const tryLine =\n      report.summary?.trim() ||\n      firstVerifyHint(report.checks) ||\n      'Wait for the relay chip to show Ready, then check again.'\n    bodyEl.textContent = `The relay starts with Maka and stops when you close the app.\\n\\nWhat to try: ${tryLine}`\n    nextBtn.disabled = false\n    nextBtn.textContent = 'Check relay'"
    if old not in t:
        raise SystemExit('wizard block missing')
    p.write_text(t.replace(old, new, 1))

def _patch_docs() -> None:
    t = Path('docs/makalight-port-status.md').read_text()
    t = t.replace(
        '**P0 relay parity:** merged PR #92 (`adaa0c0`); **Go self-check** (`internal/relay/selfcheck.go`) adds **`relay-port`** (`127.0.0.1:38473`), **`relay-restarts`** (budget vs cap 30), and **`relay-health`** with **`relayToken`** JSON validation — **field validation** still needed on Sky laptop (no new release tag from this pass).',
        '**P0 relay parity:** PR #92 + **#101 self-check**; **verify UX** (`verify_hints.go`, `relay-verify.ts`) adds **`hint`**, **`summary`**, and friendlier relay errors — **field validation** still needed on Sky laptop (no new release tag from this pass).',
    )
    t = t.replace(
        '| 3 | Setup wizard → **Check relay** | `verifySystem()` green on **`relay-lifecycle`**, **`relay-health`**, **`relay-binary`** (onboarding UI); full verify also reports **`relay-port`**, **`relay-restarts`**, **`relay-node`** |',
        '| 3 | Setup wizard → **Check relay** | Green on lifecycle, health, binary, **node**, **port**; failures show **What to try** (`hint`) |\n| 3b | Diagnostics → **Verify** (relay stopped) | `dest-hint` shows **`summary`**; drawer uses labeled checks + hints |',
    )
    Path('docs/makalight-port-status.md').write_text(t)
    t = Path('docs/makalight-debug-step-3-relay.md').read_text()
    t = t.replace(
        '2. Onboarding **Check relay** → `relay-lifecycle`, `relay-health`, `relay-binary` (wizard). Full **Verify** also checks `relay-port` (`127.0.0.1:38473`), `relay-restarts` (`N/30`), `relay-node`, `relay-orphans`.',
        '2. Onboarding **Check relay** → lifecycle, health, binary, node, port; failures show **What to try**. Full **Verify** adds restarts, orphans, and **`summary`** on failure.',
    )
    Path('docs/makalight-debug-step-3-relay.md').write_text(t)

def _patch_package() -> None:
    p = Path('package.json')
    if '"test:relay-verify"' not in p.read_text():
        p.write_text(p.read_text().replace(
            '"test:live-retry": "node scripts/live-retry.test.mjs",',
            '"test:live-retry": "node scripts/live-retry.test.mjs",\n    "test:relay-verify": "node --experimental-strip-types scripts/relay-verify.test.mjs",',
            1,
        ))

def _patch_studio_wiring() -> None:
    p = Path('scripts/studio-wiring.test.ts')
    t = p.read_text()
    if 'relay-verify' in t:
        return
    t = t.replace(
        "import { relayControlStatusShouldRetry, WHIP_DISCONNECT_GRACE_MS } from '../src/shared/live-retry.ts'",
        "import { relayControlStatusShouldRetry, WHIP_DISCONNECT_GRACE_MS } from '../src/shared/live-retry.ts'\nimport { verifyCheckLabel } from '../src/shared/relay-verify.ts'",
        1,
    )
    t = t.replace(
        "assert.equal(streamKeyValid('youtube', ''), false)\n\nconst onboardingTs",
        "assert.equal(streamKeyValid('youtube', ''), false)\nassert.equal(verifyCheckLabel('relay-port'), 'Port 38473')\nassert.match(appTs, /formatVerifyReport/)\nassert.match(appTs, /relayFailureUserMessage/)\nconst onboardingWizardTs = readFileSync(\n  new URL('../src/renderer/onboarding-wizard.ts', import.meta.url),\n  'utf8',\n)\nassert.match(onboardingWizardTs, /What to try/)\n\nconst onboardingTs",
        1,
    )
    p.write_text(t)

if __name__ == '__main__':
    main()