import { PERMISSIONS } from '@/lib/constants/permissions'

export interface KeyScopeOption {
  value: string
  label: string
  description: string
}

export const KEY_SCOPE_OPTIONS: ReadonlyArray<KeyScopeOption> = [
  {
    value: PERMISSIONS.EVENTS_VIEW,
    label: 'Lihat acara',
    description:
      'Lihat acara. Agent dapat membaca semua acara, termasuk draf. Data peserta tidak termasuk.',
  },
]

export const DEFAULT_KEY_SCOPES: string[] = [PERMISSIONS.EVENTS_VIEW]

export function keyScopeLabel(scope: string): string {
  return KEY_SCOPE_OPTIONS.find((option) => option.value === scope)?.label ?? scope
}
