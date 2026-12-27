import { useMutation } from '@tanstack/react-query'
import {
  Activity,
  Archive,
  Ban,
  BarChart3,
  BookOpen,
  CalendarDays,
  Clock,
  Copy,
  Download,
  ExternalLink,
  FileDown,
  FileArchive,
  HeartHandshake,
  IdCard,
  Link2,
  ListChecks,
  ListOrdered,
  Mail,
  MapPin,
  MessageCircle,
  Pencil,
  ScanLine,
  Trash2,
  UserRoundPlus,
  Users,
  Utensils,
} from 'lucide-react'
import { toast } from 'sonner'

import { downloadBlob } from '@/components/events/admin/download-blob'
import type { LifecycleAction } from '@/components/events/admin/EventLifecycleDialog'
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

function formatConversionRate(pageViews?: number, conversionRate?: number) {
  if (!pageViews || pageViews <= 0) return '—'
  return `${(conversionRate ?? 0).toLocaleString('id-ID', { maximumFractionDigits: 1 })}%`
}

function statusBadgeClass(status: ManagedEvent['status']) {
  if (status === 'published')
    return 'rounded-full bg-teal-100 px-2.5 py-1 text-xs font-medium text-teal-900'
  if (status === 'cancelled')
    return 'rounded-full bg-red-100 px-2.5 py-1 text-xs font-medium text-red-900 dark:bg-red-950/60 dark:text-red-200'
  return 'rounded-full bg-muted px-2.5 py-1 text-xs font-medium'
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
  const start = new Date(event.starts_at)
  const date = start.toLocaleString('id-ID', {
    timeZone: event.timezone,
    dateStyle: 'full',
    timeStyle: 'short',
  })
  const hijriDate = formatHijriDate(event.starts_at, event.timezone)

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
    <article className="min-w-0 rounded-2xl border bg-card shadow-xs">
      <div className="grid gap-6 p-5 lg:grid-cols-[minmax(0,1fr)_minmax(17rem,36%)] lg:items-center lg:p-6">
        <div className="min-w-0">
          <span className={statusBadgeClass(event.status)}>{statusLabels[event.status]}</span>
          <h2 className="mt-3 mb-2 text-xl font-semibold tracking-tight wrap-anywhere">
            {event.title}
          </h2>
          {isCancelled && event.cancel_reason && (
            <p className="mb-2 text-sm text-destructive wrap-anywhere">
              Alasan: {event.cancel_reason}
            </p>
          )}
          <div className="grid gap-1 text-sm text-muted-foreground">
            <p className="flex items-start gap-2">
              <CalendarDays className="mt-0.5 size-4 shrink-0" />
              <span>
                {date} ({event.timezone})
                {hijriDate && <span className="block text-xs">{hijriDate}</span>}
              </span>
            </p>
            <p className="flex items-start gap-2 wrap-anywhere">
              <MapPin className="mt-0.5 size-4 shrink-0" />
              {event.location}
            </p>
          </div>
        </div>
        <div>
          <dl className="grid grid-cols-3 gap-3 text-sm">
            {[
              ['Terdaftar', event.registered],
              ['Hadir', event.checked_in],
              ['Sisa kuota', Math.max(event.capacity - event.registered, 0)],
            ].map(([label, value]) => (
              <div key={label}>
                <dt className="text-muted-foreground">{label}</dt>
                <dd className="mt-1 text-2xl font-semibold tabular-nums">{value}</dd>
              </div>
            ))}
          </dl>
          <div className="mt-3 h-1.5 overflow-hidden rounded-full bg-muted">
            <div
              className="h-full rounded-full bg-teal-600"
              style={{ width: `${(event.registered / event.capacity) * 100}%` }}
            />
          </div>
          <p className="mt-2 text-xs text-muted-foreground">
            {event.registered} dari {event.capacity} tempat terisi
            {event.allow_family_registration &&
              ` · Keluarga aktif (maks. ${event.max_tickets_per_contact ?? 1}/email)`}
            {event.is_private && ' · Privat'}
            {event.require_approval && ' · Wajib approval'}
            {Boolean(event.pending_approvals) && ` · ${event.pending_approvals} menunggu`}
          </p>
          <p className="mt-1 text-xs text-muted-foreground tabular-nums">
            Kunjungan: {(event.page_views ?? 0).toLocaleString('id-ID')} · Konversi:{' '}
            {formatConversionRate(event.page_views, event.conversion_rate)}
          </p>
        </div>
      </div>
      <footer className="flex flex-wrap items-center gap-2 border-t px-4 py-3">
        {manager && (
          <>
            <Button variant="ghost" onClick={() => open({ mode: 'attendees', id: event.id })}>
              <Users />
              Peserta{event.pending_approvals ? ` (${event.pending_approvals})` : ''}
            </Button>
            <Button variant="ghost" onClick={() => open({ mode: 'monitor', id: event.id })}>
              <Activity />
              Monitor
            </Button>
            <Button variant="ghost" onClick={() => open({ mode: 'consumption', id: event.id })}>
              <Utensils />
              Konsumsi
            </Button>
            <Button variant="ghost" onClick={() => open({ mode: 'reports', id: event.id })}>
              <BarChart3 />
              Laporan
            </Button>
            <Button variant="ghost" onClick={() => open({ mode: 'invites', id: event.id })}>
              <Link2 />
              Undangan
            </Button>
            <Button variant="ghost" onClick={() => open({ mode: 'whatsapp', id: event.id })}>
              <MessageCircle />
              Templat WA
            </Button>
            <Button variant="ghost" onClick={() => open({ mode: 'email', id: event.id })}>
              <Mail />
              Email
            </Button>
            <Button variant="ghost" onClick={() => open({ mode: 'waitlist', id: event.id })}>
              <Clock />
              Antrean{event.waitlist_waiting ? ` (${event.waitlist_waiting})` : ''}
            </Button>
            <Button variant="ghost" onClick={() => open({ mode: 'edit', id: event.id })}>
              <Pencil />
              Ubah
            </Button>
            <Button variant="ghost" onClick={() => open({ mode: 'sessions', id: event.id })}>
              <ListOrdered />
              Rundown
            </Button>
            <Button variant="ghost" onClick={() => open({ mode: 'materials', id: event.id })}>
              <BookOpen />
              Materi
            </Button>
            <Button variant="ghost" onClick={() => open({ mode: 'form', id: event.id })}>
              <ListChecks />
              Formulir
            </Button>
            <Button variant="ghost" onClick={onDuplicate}>
              <Copy />
              Duplikasi
            </Button>
            <Button variant="ghost" onClick={() => open({ mode: 'staff', id: event.id })}>
              <UserRoundPlus />
              Panitia
            </Button>
            <Button variant="ghost" onClick={() => open({ mode: 'volunteers', id: event.id })}>
              <HeartHandshake />
              Relawan
            </Button>
            <Button variant="ghost" disabled={download.isPending} onClick={() => exportFile('csv')}>
              <Download />
              CSV
            </Button>
            <Button
              variant="ghost"
              disabled={download.isPending}
              onClick={() => exportFile('xlsx')}
            >
              <Download />
              XLSX
            </Button>
            <Button
              variant="ghost"
              disabled={downloadTickets.isPending}
              onClick={() => exportTickets('pdf')}
            >
              <FileDown />
              PDF Tiket
            </Button>
            <Button
              variant="ghost"
              disabled={downloadTickets.isPending}
              onClick={() => exportTickets('zip')}
            >
              <FileArchive />
              ZIP QR
            </Button>
            <Button variant="ghost" disabled={badges.printingAll} onClick={badges.printAll}>
              <IdCard />
              Cetak Tanda Nama
            </Button>
            {canCancel && (
              <Button variant="ghost" onClick={() => onLifecycle('cancel')}>
                <Ban />
                Batalkan
              </Button>
            )}
            {canArchive && (
              <Button variant="ghost" onClick={() => onLifecycle('archive')}>
                <Archive />
                Arsipkan
              </Button>
            )}
            {canDeleteDraft && (
              <Button
                variant="ghost"
                className="text-destructive hover:text-destructive"
                onClick={() => onLifecycle('delete')}
              >
                <Trash2 />
                Hapus draf
              </Button>
            )}
          </>
        )}
        {canViewPublic && (
          <Button asChild variant="ghost">
            <a href={`/e/${event.slug}`} target="_blank" rel="noreferrer">
              <ExternalLink />
              Lihat acara
            </a>
          </Button>
        )}
        {!manager && canCheckIn && event.consumption_enabled && (
          <Button variant="ghost" onClick={() => open({ mode: 'consumption', id: event.id })}>
            <Utensils />
            Konsumsi
          </Button>
        )}
        {canCheckIn && (
          <Button
            className="w-full bg-teal-800 text-white hover:bg-teal-900 sm:ml-auto sm:w-auto"
            onClick={() => open({ mode: 'scan', id: event.id })}
          >
            <ScanLine />
            Check-in
          </Button>
        )}
      </footer>
    </article>
  )
}
