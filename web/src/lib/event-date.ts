import { formatHijriDate } from './hijri-date.ts'

export interface EventSchedule {
  starts_at: string
  timezone: string
  hijri_date?: string
  end_time_label?: string
}

/** Gregorian date, e.g. "Ahad, 31 Januari 2027". Intl says "Minggu"; the community uses "Ahad". */
export function formatGregorianDate(iso: string, timezone: string): string {
  return new Intl.DateTimeFormat('id-ID', {
    weekday: 'long',
    day: 'numeric',
    month: 'long',
    year: 'numeric',
    timeZone: timezone,
  })
    .format(new Date(iso))
    .replace('Minggu', 'Ahad')
}

/** The organizer's own Hijri date wins over the computed one: calendars differ by authority. */
export function eventHijriDate(event: EventSchedule): string {
  return event.hijri_date || formatHijriDate(event.starts_at, event.timezone)
}

/** Both calendars, e.g. "Ahad, 31 Januari 2027 / 30 Rajab 1447 H · 09.00 WIB – Dzuhur". */
export function formatEventSchedule(event: EventSchedule): string {
  const date = [formatGregorianDate(event.starts_at, event.timezone), eventHijriDate(event)]
    .filter(Boolean)
    .join(' / ')
  const time = new Intl.DateTimeFormat('id-ID', {
    hour: '2-digit',
    minute: '2-digit',
    timeZoneName: 'short',
    timeZone: event.timezone,
  }).format(new Date(event.starts_at))
  return `${date} · ${time}${event.end_time_label ? ` – ${event.end_time_label}` : ''}`
}

/**
 * Hijri date of one session. Once the organizer set their own date, other days
 * show none: a computed date could contradict it.
 */
export function sessionHijriDate(startsAt: string, event: EventSchedule): string {
  const sameDay =
    formatGregorianDate(startsAt, event.timezone) ===
    formatGregorianDate(event.starts_at, event.timezone)
  if (sameDay) return eventHijriDate(event)
  return event.hijri_date ? '' : formatHijriDate(startsAt, event.timezone)
}
