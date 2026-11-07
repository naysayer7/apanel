import type { Scope } from '@/api/systemd'

type IndicatorState = 'green' | 'red' | 'yellow' | 'blue' | 'gray'

/** Status dot color of an active state */
export function stateIndicator(active: string): IndicatorState {
  switch (active) {
    case 'active':
      return 'green'
    case 'failed':
      return 'red'
    case 'activating':
    case 'deactivating':
    case 'reloading':
      return 'yellow'
    default:
      return 'gray'
  }
}

/** "active (running)", "inactive", "failed (exit-code)"... */
export function stateLabel(active: string, sub: string): string {
  return sub && sub !== active && sub !== 'dead' ? `${active} (${sub})` : active
}

export function serviceLink(scope: Scope, name: string) {
  return `/systemd/${scope}/${encodeURIComponent(name)}`
}
