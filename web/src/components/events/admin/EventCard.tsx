import { Link } from '@tanstack/react-router'
import { CalendarDays, MapPin, ScanLine, Settings2, Utensils } from 'lucide-react'

import {
  EVENT_STATUS_LABELS,
  eventStatusBadgeProps,
  formatEventDate,
  getEventDerivedState,
} from '@/components/events/admin/event-display'
import { formatConversionRate } from '@/components/events/admin/event-metrics'
import { EventCardActionsMenu } from '@/components/events/admin/EventCardActionsMenu'
import type { LifecycleAction } from '@/components/events/admin/EventLifecycleDialog'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import type { ManagedEvent } from '@/lib/api/models/admin-event'
import { formatHijriDate } from '@/lib/hijri-date'

export function EventCard({
  event,
  onDuplicate,
  onLifecycle,
}: {
  event: ManagedEvent
  onDuplicate: () => void
  onLifecycle: (action: LifecycleAction) => void
}) {
  const state = getEventDerivedState(event)
  const eventDate = formatEventDate(event.starts_at, event.timezone)
  const hijriDate = formatHijriDate(event.starts_at, event.timezone)
  const statusBadge = eventStatusBadgeProps(event.status)

  return (
    <article className="min-w-0 rounded-xl border bg-card shadow-xs">
      <div className="grid gap-4 p-4 lg:grid-cols-[minmax(0,1fr)_minmax(17rem,36%)] lg:items-center">
        <div className="min-w-0">
          <div className="flex flex-wrap items-center gap-1.5">
            <Badge
              shape="circle"
              size="sm"
              appearance="light"
              variant={statusBadge.variant}
              className={statusBadge.className}
            >
              {EVENT_STATUS_LABELS[event.status]}
            </Badge>
            {state.isFull && (
              <Badge shape="circle" size="sm" appearance="light" variant="warning">
                Penuh
              </Badge>
            )}
            {event.allow_family_registration && (
              <Badge shape="circle" size="sm" variant="outline">
                Keluarga ≤{state.maxTickets}
              </Badge>
            )}
            {event.is_private && (
              <Badge shape="circle" size="sm" variant="outline">
                Privat
              </Badge>
            )}
            {event.require_approval && (
              <Badge shape="circle" size="sm" variant="outline">
                Perlu approval
              </Badge>
            )}
          </div>
          <h2 className="mt-2 mb-1.5 text-lg font-semibold tracking-tight wrap-anywhere">
            <Link
              to="/events/$eventId"
              params={{ eventId: event.id }}
              className="hover:underline focus-visible:underline focus-visible:outline-none"
            >
              {event.title}
            </Link>
          </h2>
          {state.isCancelled && event.cancel_reason && (
            <p className="mb-1.5 text-xs text-destructive wrap-anywhere">
              Alasan: {event.cancel_reason}
            </p>
          )}
          <div className="grid gap-1 text-xs text-muted-foreground">
            <p className="flex items-start gap-1.5">
              <CalendarDays className="mt-0.5 size-3.5 shrink-0" />
              <span>
                {eventDate}
                {hijriDate && <span className="text-muted-foreground/80"> · {hijriDate}</span>}
              </span>
            </p>
            <p className="flex items-start gap-1.5 wrap-anywhere">
              <MapPin className="mt-0.5 size-3.5 shrink-0" />
              {event.location}
            </p>
          </div>
        </div>
        <div>
          <dl className="grid grid-cols-3 gap-2.5 text-xs">
            {[
              ['Terdaftar', event.registered],
              ['Hadir', event.checked_in],
              ['Sisa kuota', state.remainingQuota],
            ].map(([label, value]) => (
              <div key={label}>
                <dt className="text-muted-foreground">{label}</dt>
                <dd className="mt-0.5 text-xl leading-tight font-semibold tabular-nums">{value}</dd>
              </div>
            ))}
          </dl>
          <div className="mt-2.5 h-1.5 overflow-hidden rounded-full bg-muted">
            <div
              className={
                state.isFull
                  ? 'h-full rounded-full bg-amber-500'
                  : 'h-full rounded-full bg-teal-600'
              }
              style={{ width: `${state.fillPercent}%` }}
            />
          </div>
          <p className="mt-1.5 text-xs text-muted-foreground tabular-nums">
            {event.registered} dari {event.capacity} tempat terisi
            {Boolean(event.pending_approvals) && ` · ${event.pending_approvals} menunggu`}
            {' · '}Kunjungan: {(event.page_views ?? 0).toLocaleString('id-ID')}
            {' · '}Konversi:{' '}
            {formatConversionRate(event.page_views, event.registered, event.conversion_rate)}
          </p>
        </div>
      </div>
      <footer className="flex flex-wrap items-center justify-between gap-2 border-t px-4 py-2.5">
        <div className="flex min-w-0 items-center gap-1">
          {state.isManager && (
            <>
              <Button asChild variant="outline" size="sm">
                <Link to="/events/$eventId" params={{ eventId: event.id }}>
                  <Settings2 />
                  Kelola
                  {event.pending_approvals ? ` (${event.pending_approvals})` : ''}
                </Link>
              </Button>
              <EventCardActionsMenu
                event={event}
                onDuplicate={onDuplicate}
                onLifecycle={onLifecycle}
                canViewPublic={state.canViewPublic}
                canCancel={state.canCancel}
                canArchive={state.canArchive}
                canDeleteDraft={state.canDeleteDraft}
              />
            </>
          )}
          {!state.isManager && state.canCheckIn && event.consumption_enabled && (
            <Button asChild variant="ghost" size="sm">
              <Link
                to="/events/$eventId"
                params={{ eventId: event.id }}
                search={{ tab: 'content' }}
              >
                <Utensils />
                Konsumsi
              </Link>
            </Button>
          )}
        </div>
        <div className="flex shrink-0 items-center gap-1.5">
          {state.canCheckIn && (
            <Button asChild size="sm" className="bg-teal-800 text-white hover:bg-teal-900">
              <Link
                to="/events/$eventId"
                params={{ eventId: event.id }}
                search={{ tab: 'checkin' }}
              >
                <ScanLine />
                Check-in
              </Link>
            </Button>
          )}
        </div>
      </footer>
    </article>
  )
}
