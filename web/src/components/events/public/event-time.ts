import type { PublicEvent } from '@/lib/api/queries/public-events'

export function registrationState(event: PublicEvent, now = Date.now()) {
  if (event.status === 'cancelled') return 'Dibatalkan'
  if (event.status === 'archived') return 'Diarsipkan'
  if (event.status === 'closed' || now >= Date.parse(event.registration_closes_at)) return 'Ditutup'
  if (now < Date.parse(event.registration_opens_at)) return 'Segera dibuka'
  if (event.registered + (event.waitlist_offered ?? 0) >= event.capacity) return 'Kuota penuh'
  return 'Terbuka'
}
