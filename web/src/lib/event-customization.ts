import { contrastRatio, hexToLinear, relativeLuminance } from './color-contrast.ts'

export const DEFAULT_EVENT_THEME_COLOR = '#1c6b45'
export const DEFAULT_EVENT_CTA_TEXT = 'Daftar dan dapatkan tiket'

export const EVENT_CUSTOM_LIMITS = {
  ctaText: 80,
  extraLinks: 10,
  linkLabel: 80,
  linkUrl: 1000,
  ticketHolderInfo: 2000,
} as const

export const THEME_COLOR_PRESETS = [
  { name: 'Hijau zamrud', value: '#1c6b45' },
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

// Mirrors minThemeContrast in server/internal/lib/eventcustom; the server has the final say.
const MIN_THEME_CONTRAST = 4.5
const WHITE_LUMINANCE = 1

/** Why the color cannot be used, or '' when it is empty or white button text stays readable on it. */
export function themeColorError(value: string): string {
  const color = value.trim()
  if (!color) return ''
  if (!isValidHexColor(color)) return 'Warna tema harus berupa kode hex 6 digit, misalnya #086451.'
  const ratio = contrastRatio(relativeLuminance(hexToLinear(color)), WHITE_LUMINANCE)
  if (ratio >= MIN_THEME_CONTRAST) return ''
  return 'Warna tema terlalu terang, sehingga teks putih pada tombol sulit dibaca. Pilih warna yang lebih gelap.'
}

/** Events saved before the contrast rule may hold an unreadable color; they fall back to the default. */
export function resolveThemeColor(value?: string): string {
  const trimmed = value?.trim() ?? ''
  return trimmed && !themeColorError(trimmed) ? trimmed.toLowerCase() : DEFAULT_EVENT_THEME_COLOR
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
