const HIJRI_CALENDARS = ['islamic-umalqura', 'islamic'] as const
const DEFAULT_LOCALE = 'id-ID'

type DateInput = Date | string | number | null | undefined

function toValidDate(value: DateInput): Date | null {
  if (value === null || value === undefined || value === '') return null
  const date = value instanceof Date ? value : new Date(value)
  if (Number.isNaN(date.getTime())) return null
  return date
}

function createFormatter(calendar: string, timeZone?: string): Intl.DateTimeFormat | null {
  try {
    return new Intl.DateTimeFormat(`${DEFAULT_LOCALE}-u-ca-${calendar}`, {
      day: 'numeric',
      month: 'long',
      year: 'numeric',
      ...(timeZone ? { timeZone } : {}),
    })
  } catch {
    return null
  }
}

function resolveFormatter(timeZone?: string): Intl.DateTimeFormat | null {
  for (const calendar of HIJRI_CALENDARS) {
    const withZone = createFormatter(calendar, timeZone)
    if (withZone) return withZone
    if (!timeZone) continue
    const withoutZone = createFormatter(calendar)
    if (withoutZone) return withoutZone
  }
  return null
}

function formatParts(formatter: Intl.DateTimeFormat, date: Date): string {
  const parts = formatter.formatToParts(date)
  const day = parts.find((part) => part.type === 'day')?.value
  const month = parts.find((part) => part.type === 'month')?.value
  const year = parts.find((part) => part.type === 'year')?.value
  if (!day || !month || !year) return ''
  return `${day} ${month} ${year} H`
}

/**
 * Format a Gregorian date into a Hijri date string (e.g. "18 Rajab 1448 H")
 * using `Intl.DateTimeFormat` with the `islamic-umalqura` calendar and safe fallbacks.
 */
export function formatHijriDate(value: DateInput, timeZone?: string): string {
  const date = toValidDate(value)
  if (!date) return ''

  const formatter = resolveFormatter(timeZone)
  if (!formatter) return ''

  try {
    return formatParts(formatter, date)
  } catch {
    return ''
  }
}

/**
 * Splits plain "30 Rajab 1448 H" text for display. Organizers type this field freely, so any
 * other shape (ranges, notes) returns null and must be shown whole.
 */
export function splitHijriDate(text: string) {
  const match = /^(\d{1,2}) ([\p{L}'’‘ʿʾ -]+) (\d{4} H)$/u.exec(text)
  return match && { day: match[1], month: match[2], year: match[3] }
}
