import type { RelaySnapshot } from './relay-snapshot'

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
  return lines.join('\n')
}

export function formatVerifyReport(report: VerifyReportShape): string {
  const lines = report.checks.map((c) => formatVerifyCheckLine(c))
  lines.unshift(report.ok ? 'Verification PASSED' : 'Verification FAILED')
  if (!report.ok) {
    const summary = report.summary?.trim() || firstVerifyHint(report.checks)
    if (summary) lines.splice(1, 0, '', `What to try: ${summary}`)
  }
  return lines.join('\n')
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
  if (lower.includes('node') && lower.includes('not found')) return 'Portable Node (node\\node.exe) missing — reinstall MakaLight-amd64-installer.exe.'
  if (lower.includes('econnrefused') || lower.includes('connection refused')) return 'Relay not listening on 127.0.0.1:38473 — wait for Ready or press Start relay.'
  if (lower.includes('recovery budget') || lower.includes('/30')) return 'Relay auto-recovery exhausted — quit Maka completely and reopen.'
  if (raw.length > 220) return raw.slice(0, 217) + '…'
  return raw
}

export function relayErrorPlain(error: RelaySnapshot['error']): string {
  if (error == null || error === '') return ''
  return typeof error === 'string' ? error : String(error)
}
