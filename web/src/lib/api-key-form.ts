import type { APIKeyExpiryDto } from './api/dtos/api-key.ts'

export type ExpiryChoice = '30' | '90' | '365' | 'date' | 'never'

export type ExpiryResult = { ok: true; payload: APIKeyExpiryDto } | { ok: false; message: string }

export interface APIKeyLifecycle {
  last_used_at: string | null
  expires_at: string | null
  revoked_at: string | null
  created_at: string
}

export type APIKeyStatus = 'active' | 'expired' | 'revoked'

export const DEFAULT_EXPIRY_CHOICE: ExpiryChoice = '90'
export const STALE_DAYS = 90
const DAY_MS = 24 * 60 * 60 * 1000

const PRESET_DAYS: Partial<Record<ExpiryChoice, number>> = {
  '30': 30,
  '90': 90,
  '365': 365,
}

export const EXPIRY_OPTIONS: ReadonlyArray<{ value: ExpiryChoice; label: string }> = [
  { value: '30', label: '30 hari' },
  { value: '90', label: '90 hari' },
  { value: '365', label: '365 hari' },
  { value: 'date', label: 'Tanggal tertentu' },
  { value: 'never', label: 'Tanpa kedaluwarsa' },
]

export const NEVER_EXPIRES_WARNING =
  'Kunci ini berlaku sampai Anda mencabutnya. Jika bocor, orang lain bisa terus memakainya. Cabut bila sudah tidak diperlukan.'

const DATE_PATTERN = /^(\d{4})-(\d{2})-(\d{2})$/

function parseEndOfLocalDay(date: string): Date | null {
  const match = DATE_PATTERN.exec(date.trim())
  if (!match) return null
  const year = Number(match[1])
  const month = Number(match[2])
  const day = Number(match[3])
  const parsed = new Date(year, month - 1, day, 23, 59, 59, 0)
  const valid =
    parsed.getFullYear() === year && parsed.getMonth() === month - 1 && parsed.getDate() === day
  return valid ? parsed : null
}

/** Builds the mutually exclusive expiry fields expected by POST /admin/api-keys. */
export function expiryPayload(
  choice: ExpiryChoice,
  date: string,
  now: Date = new Date(),
): ExpiryResult {
  if (choice === 'never') {
    return { ok: true, payload: { never_expires: true } }
  }
  const presetDays = PRESET_DAYS[choice]
  if (presetDays !== undefined) {
    return {
      ok: true,
      payload: { expires_at: new Date(now.getTime() + presetDays * DAY_MS).toISOString() },
    }
  }
  if (!date.trim()) {
    return { ok: false, message: 'Pilih tanggal kedaluwarsa.' }
  }
  const endOfDay = parseEndOfLocalDay(date)
  if (!endOfDay) {
    return { ok: false, message: 'Format tanggal kedaluwarsa tidak valid.' }
  }
  if (endOfDay.getTime() <= now.getTime()) {
    return { ok: false, message: 'Tanggal kedaluwarsa sudah lewat.' }
  }
  return { ok: true, payload: { expires_at: endOfDay.toISOString() } }
}

export function isExpired(
  key: Pick<APIKeyLifecycle, 'expires_at'>,
  now: Date = new Date(),
): boolean {
  if (!key.expires_at) return false
  return new Date(key.expires_at).getTime() <= now.getTime()
}

export function apiKeyStatus(
  key: Pick<APIKeyLifecycle, 'revoked_at' | 'expires_at'>,
  now: Date = new Date(),
): APIKeyStatus {
  if (key.revoked_at) return 'revoked'
  if (isExpired(key, now)) return 'expired'
  return 'active'
}

/** Active keys unused for 90 days or more (falling back to creation time) are flagged stale. */
export function isStale(key: APIKeyLifecycle, now: Date = new Date()): boolean {
  if (apiKeyStatus(key, now) !== 'active') return false
  const reference = key.last_used_at ?? key.created_at
  const elapsed = now.getTime() - new Date(reference).getTime()
  return elapsed >= STALE_DAYS * DAY_MS
}

export function formatExpiryDate(iso: string): string {
  return new Intl.DateTimeFormat('id-ID', {
    day: 'numeric',
    month: 'long',
    year: 'numeric',
  }).format(new Date(iso))
}
