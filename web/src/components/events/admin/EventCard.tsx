import { useMutation } from '@tanstack/react-query'
import {
  Activity,
  CalendarDays,
  ExternalLink,
  MapPin,
  ScanLine,
  Users,
  Utensils,
} from 'lucide-react'
import { toast } from 'sonner'

import { downloadBlob } from '@/components/events/admin/download-blob'
import { formatConversionRate } from '@/components/events/admin/event-metrics'
import { EventCardActionsMenu } from '@/components/events/admin/EventCardActionsMenu'
import type { LifecycleAction } from '@/components/events/admin/EventLifecycleDialog'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { useBadgePrint } from '@/hooks/use-badge-print'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import type { ManagedEvent } from '@/lib/api/models/admin-event'
import { adminEventQueries } from '@/lib/api/queries/admin-events'
import { formatHijriDate } from '@/lib/hijri-date'

export type DashboardPanel =
  | { mode: 'create' }
  | {
      mode:
        | 'edit'
        | 'sessions'
        | 'materials'
        | 'form'
        | 'scan'
        | 'staff'
        | 'volunteers'
        | 'attendees'
        | 'monitor'
        | 'consumption'
        | 'reports'
        | 'waitlist'
        | 'invites'
        | 'whatsapp'
        | 'email'
      id: string
    }

const statusLabels: Record<ManagedEvent['status'], string> = {
  draft: 'Draf',
  published: 'Terbit',
  closed: 'Pendaftaran ditutup',
  cancelled: 'Dibatalkan',
  archived: 'Diarsipkan',
}

function statusBadgeProps(status: ManagedEvent['status']): {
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

function formatEventDate(startsAt: string, timezone: string) {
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

export function EventCard({
  event,
  open,
  onDuplicate,
  onLifecycle,
}: {
  event: ManagedEvent
  open: (panel: DashboardPanel) => void
  onDuplicate: () => void
  onLifecycle: (action: LifecycleAction) => void
}) {
  const download = useMutation(adminEventQueries.download())
  const downloadTickets = useMutation(adminEventQueries.downloadTickets())
  const badges = useBadgePrint(event.id, event.slug)
  const manager = event.role === 'manager'
  const isDraft = event.status === 'draft'
  const isCancelled = event.status === 'cancelled'
  const isArchived = event.status === 'archived'
  const canViewPublic = !isDraft && !isArchived
  const canCheckIn = event.status === 'published' || event.status === 'closed'
  const canCancel = event.status === 'published' || event.status === 'closed'
  const canArchive = !isDraft && !isArchived
  const canDeleteDraft = isDraft && event.registered === 0
  const remainingQuota = Math.max(event.capacity - event.registered, 0)
  const isFull = event.capacity > 0 && remainingQuota === 0
  const fillPercent =
    event.capacity > 0 ? Math.min(100, Math.max(0, (event.registered / event.capacity) * 100)) : 0
  const maxTickets = event.max_tickets_per_contact ?? 1
  const eventDate = formatEventDate(event.starts_at, event.timezone)
  const hijriDate = formatHijriDate(event.starts_at, event.timezone)
  const statusBadge = statusBadgeProps(event.status)

  function exportFile(format: 'csv' | 'xlsx') {
    download.mutate(
      { id: event.id, format },
      {
        onSuccess: (blob) => downloadBlob(blob, `peserta-${event.slug}.${format}`),
        onError: () => toast.error('Gagal mengunduh daftar peserta. Coba lagi.'),
      },
    )
  }

  function exportTickets(format: 'pdf' | 'zip') {
    const filename =
      format === 'pdf' ? `tiket-semua-${event.slug}.pdf` : `qr-tiket-${event.slug}.zip`
    downloadTickets.mutate(
      { id: event.id, format },
      {
        onSuccess: (blob) => downloadBlob(blob, filename),
        onError: (err) => toast.error(axiosErrorMessage(err) || 'Gagal mengunduh tiket massal.'),
      },
    )
  }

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
              {statusLabels[event.status]}
            </Badge>
            {isFull && (
              <Badge shape="circle" size="sm" appearance="light" variant="warning">
                Penuh
              </Badge>
            )}
            {event.allow_family_registration && (
              <Badge shape="circle" size="sm" variant="outline">
                Keluarga ≤{maxTickets}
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
            {event.title}
          </h2>
          {isCancelled && event.cancel_reason && (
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
              ['Sisa kuota', remainingQuota],
            ].map(([label, value]) => (
              <div key={label}>
                <dt className="text-muted-foreground">{label}</dt>
                <dd className="mt-0.5 text-xl font-semibold leading-tight tabular-nums">{value}</dd>
              </div>
            ))}
          </dl>
          <div className="mt-2.5 h-1.5 overflow-hidden rounded-full bg-muted">
            <div
              className={
                isFull ? 'h-full rounded-full bg-amber-500' : 'h-full rounded-full bg-teal-600'
              }
              style={{ width: `${fillPercent}%` }}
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
          {manager && (
            <>
              <Button
                variant="ghost"
                size="sm"
                onClick={() => open({ mode: 'attendees', id: event.id })}
              >
                <Users />
                Peserta{event.pending_approvals ? ` (${event.pending_approvals})` : ''}
              </Button>
              <Button
                variant="ghost"
                size="sm"
                onClick={() => open({ mode: 'monitor', id: event.id })}
              >
                <Activity />
                Monitor
              </Button>
              <EventCardActionsMenu
                event={event}
                open={open}
                onDuplicate={onDuplicate}
                onLifecycle={onLifecycle}
                onExport={exportFile}
                onExportTickets={exportTickets}
                onPrintBadges={badges.printAll}
                exporting={download.isPending}
                exportingTickets={downloadTickets.isPending}
                printingBadges={badges.printingAll}
                canCancel={canCancel}
                canArchive={canArchive}
                canDeleteDraft={canDeleteDraft}
              />
            </>
          )}
          {!manager && canCheckIn && event.consumption_enabled && (
            <Button
              variant="ghost"
              size="sm"
              onClick={() => open({ mode: 'consumption', id: event.id })}
            >
              <Utensils />
              Konsumsi
            </Button>
          )}
        </div>
        <div className="flex shrink-0 items-center gap-1.5">
          {canViewPublic && (
            <Button asChild variant="ghost" size="sm">
              <a href={`/e/${event.slug}`} target="_blank" rel="noreferrer">
                <ExternalLink />
                Lihat acara
              </a>
            </Button>
          )}
          {canCheckIn && (
            <Button
              size="sm"
              className="bg-teal-800 text-white hover:bg-teal-900"
              onClick={() => open({ mode: 'scan', id: event.id })}
            >
              <ScanLine />
              Check-in
            </Button>
          )}
        </div>
      </footer>
    </article>
  )
}
