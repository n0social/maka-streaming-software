import type { StudioPortFlags } from '../shared/studio-port-flags'

function hideElement(el: HTMLElement | null): void {
  if (!el) return
  el.hidden = true
  el.setAttribute('aria-hidden', 'true')
}

function hideCheckboxRow(inputId: string): void {
  const input = document.getElementById(inputId)
  const label = input?.closest('label.check')
  hideElement(label instanceof HTMLElement ? label : null)
}

export function applyStudioPortFlags(flags: StudioPortFlags): void {
  if (!flags.virtualCamera) {
    hideElement(document.getElementById('btn-start-vcam'))
    hideElement(document.getElementById('stat-vcam'))
    hideElement(document.getElementById('vcam-unavailable-dialog'))
  }

  if (!flags.minimizeToTrayWhileLive) {
    hideCheckboxRow('set-tray-live')
  }

  if (!flags.autoUpdate) {
    hideCheckboxRow('set-auto-update')
    hideElement(document.getElementById('btn-check-updates'))
    hideElement(document.getElementById('update-banner'))
    document.body.classList.remove('update-banner-visible')
  }
}
