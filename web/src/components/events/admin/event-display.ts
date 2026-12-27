import type { ManagedEvent } from '@/lib/api/models/admin-event'

export const EVENT_DETAIL_TABS = ['summary', 'attendees', 'checkin', 'content', 'team'] as const
export type EventDetailTab = (typeof EVENT_DETAIL_TABS)[number]

export function isEventDetailTab(value: unknown): value is EventDetailTab {
  return typeof value === 'string' && (EVENT_DETAIL_TABS as readonly string[]).includes(value)
}

export const EVENT_STATUS_LABELS: Record<ManagedEvent['status'], string> = {
  draft: 'Draf',
  published: 'Terbit',
  closed: 'Pendaftaran ditutup',
  cancelled: 'Dibatalkan',
  archived: 'Diarsipkan',
}

export function eventStatusBadgeProps(status: ManagedEvent['status']): {
  variant: 'secondary' | 'destructive' | 'success'
  className?: string
} {
  if (status === 'published')
    return {
      variant: 'success',
      className: 'bg-teal-100 text-teal-900 dark:bg-teal-950/60 dark:text-teal-200',
    }
  if (status === 'cancelled') return { variant: 'destructive' }
  return { variant: 'secondary' }
}

export function formatEventDate(startsAt: string, timezone: string) {
  const start = new Date(startsAt)
  const datePart = start.toLocaleDateString('id-ID', {
    timeZone: timezone,
    weekday: 'short',
    day: 'numeric',
    month: 'short',
    year: 'numeric',
  })
  const timePart = start.toLocaleTimeString('id-ID', {
    timeZone: timezone,
    hour: '2-digit',
    minute: '2-digit',
    timeZoneName: 'short',
  })
  return `${datePart} · ${timePart}`
}

export function getEventDerivedState(event: ManagedEvent) {
  const isManager = event.role === 'manager'
  const isDraft = event.status === 'draft'
  const isCancelled = event.status === 'cancelled'
  const isArchived = event.status === 'archived'
  const remainingQuota = Math.max(event.capacity - event.registered, 0)
  const isFull = event.capacity > 0 && remainingQuota === 0
  const fillPercent =
    event.capacity > 0 ? Math.min(100, Math.max(0, (event.registered / event.capacity) * 100)) : 0

  return {
    isManager,
    isDraft,
    isCancelled,
    isArchived,
    canViewPublic: !isDraft && !isArchived,
    canCheckIn: event.status === 'published' || event.status === 'closed',
    canCancel: event.status === 'published' || event.status === 'closed',
    canArchive: !isDraft && !isArchived,
    canDeleteDraft: isDraft && event.registered === 0,
    remainingQuota,
    isFull,
    fillPercent,
    maxTickets: event.max_tickets_per_contact ?? 1,
  }
}
