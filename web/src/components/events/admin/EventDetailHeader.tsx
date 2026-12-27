import { Link } from '@tanstack/react-router'
import { CalendarDays, ExternalLink, MapPin, ScanLine } from 'lucide-react'

import {
  EVENT_STATUS_LABELS,
  eventStatusBadgeProps,
  formatEventDate,
  getEventDerivedState,
} from '@/components/events/admin/event-display'
import { formatConversionRate } from '@/components/events/admin/event-metrics'
import { Badge } from '@/components/ui/badge'
import {
  Breadcrumb,
  BreadcrumbItem,
  BreadcrumbLink,
  BreadcrumbList,
  BreadcrumbPage,
  BreadcrumbSeparator,
} from '@/components/ui/breadcrumb'
import { Button } from '@/components/ui/button'
import type { ManagedEvent } from '@/lib/api/models/admin-event'
import { formatHijriDate } from '@/lib/hijri-date'

export function EventDetailHeader({
  event,
  onOpenCheckIn,
}: {
  event: ManagedEvent
  onOpenCheckIn: () => void
}) {
  const state = getEventDerivedState(event)
  const statusBadge = eventStatusBadgeProps(event.status)
  const eventDate = formatEventDate(event.starts_at, event.timezone)
  const hijriDate = formatHijriDate(event.starts_at, event.timezone)

  const kpis: Array<[string, number | string]> = [
    ['Terdaftar', event.registered],
    ['Hadir', event.checked_in],
    ['Sisa kuota', state.remainingQuota],
    ['Antrean', event.waitlist_waiting ?? 0],
  ]

  return (
    <div className="grid gap-4">
      <Breadcrumb>
        <BreadcrumbList>
          <BreadcrumbItem>
            <BreadcrumbLink asChild>
              <Link to="/dashboard">Acara saya</Link>
            </BreadcrumbLink>
          </BreadcrumbItem>
          <BreadcrumbSeparator />
          <BreadcrumbItem>
            <BreadcrumbPage className="max-w-[28rem] truncate">{event.title}</BreadcrumbPage>
          </BreadcrumbItem>
        </BreadcrumbList>
      </Breadcrumb>

      <header className="min-w-0 rounded-xl border bg-card p-4 shadow-xs sm:p-5">
        <div className="grid gap-4 lg:grid-cols-[minmax(0,1fr)_auto] lg:items-start">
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

            <h1 className="mt-2 text-xl font-semibold tracking-tight wrap-anywhere sm:text-2xl">
              {event.title}
            </h1>

            {state.isCancelled && event.cancel_reason && (
              <p className="mt-1 text-xs text-destructive wrap-anywhere">
                Alasan: {event.cancel_reason}
              </p>
            )}

            <div className="mt-2 flex flex-wrap gap-x-4 gap-y-1 text-xs text-muted-foreground">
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

          <div className="flex shrink-0 flex-wrap items-center gap-2">
            {state.canViewPublic && (
              <Button asChild variant="outline" size="sm">
                <a href={`/e/${event.slug}`} target="_blank" rel="noreferrer">
                  <ExternalLink />
                  Lihat acara
                </a>
              </Button>
            )}
            {state.canCheckIn && (
              <Button
                size="sm"
                className="bg-teal-800 text-white hover:bg-teal-900"
                onClick={onOpenCheckIn}
              >
                <ScanLine />
                Check-in
              </Button>
            )}
          </div>
        </div>

        <div className="mt-4 border-t pt-4">
          <div className="grid gap-3 lg:grid-cols-[minmax(0,1fr)_auto] lg:items-end">
            <dl className="grid grid-cols-2 gap-3 sm:grid-cols-4">
              {kpis.map(([label, value]) => (
                <div key={label}>
                  <dt className="text-xs text-muted-foreground">{label}</dt>
                  <dd className="mt-0.5 text-xl leading-tight font-semibold tabular-nums">
                    {value}
                  </dd>
                </div>
              ))}
            </dl>
            <div className="min-w-0 text-xs text-muted-foreground tabular-nums lg:text-right">
              {event.registered} dari {event.capacity} tempat terisi
              {Boolean(event.pending_approvals) && ` · ${event.pending_approvals} menunggu`}
              {' · '}Kunjungan: {(event.page_views ?? 0).toLocaleString('id-ID')}
              {' · '}Konversi:{' '}
              {formatConversionRate(event.page_views, event.registered, event.conversion_rate)}
            </div>
          </div>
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
        </div>
      </header>
    </div>
  )
}
