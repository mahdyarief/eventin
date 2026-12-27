import type { PublicEvent } from '@/lib/api/queries/public-events'

export function eventTime(event: PublicEvent, format: Intl.DateTimeFormatOptions) {
  return new Intl.DateTimeFormat('id-ID', { ...format, timeZone: event.timezone }).format(
    new Date(event.starts_at),
  )
}

export function schedule(event: PublicEvent) {
  return (
    eventTime(event, { weekday: 'long', day: 'numeric', month: 'long', year: 'numeric' }) +
    ' · ' +
    eventTime(event, { hour: '2-digit', minute: '2-digit', timeZoneName: 'short' })
  )
}

export function registrationState(event: PublicEvent) {
  if (event.status === 'cancelled') return 'Dibatalkan'
  if (event.status === 'archived') return 'Diarsipkan'
  const now = Date.now()
  if (event.status === 'closed' || now >= Date.parse(event.registration_closes_at)) return 'Ditutup'
  if (now < Date.parse(event.registration_opens_at)) return 'Segera dibuka'
  if (event.registered + (event.waitlist_offered ?? 0) >= event.capacity) return 'Kuota penuh'
  return 'Terbuka'
}
