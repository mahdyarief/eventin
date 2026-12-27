export const DEFAULT_EVENT_THEME_COLOR = '#086451'
export const DEFAULT_EVENT_CTA_TEXT = 'Daftar dan dapatkan tiket'

export const EVENT_CUSTOM_LIMITS = {
  ctaText: 80,
  extraLinks: 10,
  linkLabel: 80,
  linkUrl: 1000,
  ticketHolderInfo: 2000,
} as const

export const THEME_COLOR_PRESETS = [
  { name: 'Hijau zamrud', value: '#086451' },
  { name: 'Biru laut', value: '#0f5f73' },
  { name: 'Indigo', value: '#3730a3' },
  { name: 'Merah marun', value: '#881337' },
  { name: 'Abu-abu tua', value: '#334155' },
  { name: 'Cokelat hangat', value: '#92400e' },
] as const

const HEX_COLOR_RE = /^#[0-9a-fA-F]{6}$/

export function isValidHexColor(value: string): boolean {
  return HEX_COLOR_RE.test(value.trim())
}

export function resolveThemeColor(value?: string): string {
  const trimmed = value?.trim() ?? ''
  return isValidHexColor(trimmed) ? trimmed.toLowerCase() : DEFAULT_EVENT_THEME_COLOR
}

export function resolveCtaText(value?: string): string {
  const trimmed = value?.trim() ?? ''
  return trimmed || DEFAULT_EVENT_CTA_TEXT
}

export function isSafeHttpsUrl(value: string): boolean {
  const trimmed = value.trim()
  if (!trimmed || trimmed.length > EVENT_CUSTOM_LIMITS.linkUrl) return false
  try {
    const parsed = new URL(trimmed)
    return (
      parsed.protocol === 'https:' &&
      Boolean(parsed.hostname) &&
      !parsed.username &&
      !parsed.password
    )
  } catch {
    return false
  }
}
