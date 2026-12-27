import { useQuery, useMutation } from '@tanstack/react-query'
import { Link } from '@tanstack/react-router'
import {
  Archive,
  Ban,
  CalendarDays,
  Clock,
  Copy,
  Download,
  ExternalLink,
  Link2,
  ListChecks,
  ListOrdered,
  Mail,
  MapPin,
  MessageCircle,
  Pencil,
  Plus,
  RefreshCw,
  ScanLine,
  Trash2,
  UserRoundPlus,
  Users,
} from 'lucide-react'
import { useState } from 'react'
import { toast } from 'sonner'

import AttendeeManager from '@/components/events/admin/attendees/AttendeeManager'
import CheckIn from '@/components/events/admin/CheckIn'
import { downloadBlob } from '@/components/events/admin/download-blob'
import { EventDuplicateDialog } from '@/components/events/admin/EventDuplicateDialog'
import EventForm from '@/components/events/admin/EventForm'
import { EventFormBuilder } from '@/components/events/admin/EventFormBuilder'
import { EventSessionsEditor } from '@/components/events/admin/EventSessionsEditor'
import {
  EventLifecycleDialog,
  type LifecycleAction,
} from '@/components/events/admin/EventLifecycleDialog'
import StaffForm from '@/components/events/admin/StaffForm'
import { InviteManager } from '@/components/events/admin/InviteManager'
import { WaitlistManager } from '@/components/events/admin/WaitlistManager'
import { EventEmailTemplateEditor } from '@/components/events/admin/EmailTemplateEditor'
import { EventWhatsAppTemplateEditor } from '@/components/events/admin/WhatsAppTemplateEditor'
import { Button } from '@/components/ui/button'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import type { ManagedEvent } from '@/lib/api/models/admin-event'
import { queries } from '@/lib/api/queries'
import { adminEventQueries } from '@/lib/api/queries/admin-events'
import { ROLES } from '@/lib/constants/auth'

const titles = {
  create: 'Buat acara',
  edit: 'Ubah acara',
  sessions: 'Rundown & sesi',
  form: 'Formulir pendaftaran',
  scan: 'Check-in peserta',
  staff: 'Atur akses panitia',
  attendees: 'Kelola peserta',
  waitlist: 'Daftar tunggu',
  invites: 'Undangan privat',
  whatsapp: 'Templat WhatsApp',
  email: 'Templat & antrean email',
}
type Panel =
  | { mode: 'create' }
  | {
      mode:
        | 'edit'
        | 'sessions'
        | 'form'
        | 'scan'
        | 'staff'
        | 'attendees'
        | 'waitlist'
        | 'invites'
        | 'whatsapp'
        | 'email'
      id: string
    }
type Filter = 'active' | 'archived' | 'all'
const labels: Record<ManagedEvent['status'], string> = {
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

export function Dashboard() {
  const profile = useQuery(queries.auth.profile())
  const user = profile.data?.data
  const canCreate = user?.role === ROLES.SUPER_USER
  const list = useQuery(adminEventQueries.list(user?.id))
  const canOpenDirectory =
    canCreate || (list.data?.some((event) => event.role === 'manager') ?? false)
  const [panel, setPanel] = useState<Panel>()
  const [filter, setFilter] = useState<Filter>('active')
  const [lifecycle, setLifecycle] = useState<{ event: ManagedEvent; action: LifecycleAction }>()
  const [duplicating, setDuplicating] = useState<ManagedEvent>()
  const current =
    panel && panel.mode !== 'create' ? list.data?.find((event) => event.id === panel.id) : undefined
  const close = () => setPanel(undefined)
  const error = profile.error ?? list.error
  const filteredEvents = list.data?.filter((event) => {
    if (filter === 'active') return event.status !== 'archived'
    if (filter === 'archived') return event.status === 'archived'
    return true
  })
  const archivedCount = list.data?.filter((event) => event.status === 'archived').length ?? 0
  const lastUpdate = list.dataUpdatedAt
    ? new Date(list.dataUpdatedAt).toLocaleTimeString('id-ID', {
        hour: '2-digit',
        minute: '2-digit',
        second: '2-digit',
      })
    : null
  return (
    <main className="mx-auto grid w-full max-w-6xl min-w-0 gap-6 py-3 md:px-5 md:py-6">
      <header className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight sm:text-3xl">Acara saya</h1>
          {lastUpdate && (
            <p className="mt-1 text-sm text-muted-foreground">Diperbarui pukul {lastUpdate}</p>
          )}
        </div>
        <div className="flex items-center gap-2">
          <Button
            variant="outline"
            size="icon"
            aria-label="Perbarui daftar acara"
            disabled={list.isFetching}
            onClick={() => (profile.error ? profile.refetch() : list.refetch())}
          >
            <RefreshCw className={list.isFetching ? 'animate-spin' : ''} />
          </Button>
          {canOpenDirectory && (
            <>
              <Button asChild variant="outline">
                <Link to="/attendees">
                  <Users />
                  Direktori jamaah
                </Link>
              </Button>
              <Button asChild variant="outline">
                <Link to="/email-history">
                  <Mail />
                  Riwayat email
                </Link>
              </Button>
            </>
          )}
          {canCreate && (
            <Button onClick={() => setPanel({ mode: 'create' })}>
              <Plus />
              Buat acara
            </Button>
          )}
        </div>
      </header>
      {error && (
        <p
          role="alert"
          className="rounded-lg border border-destructive p-4 text-sm text-destructive"
        >
          {axiosErrorMessage(error)}
        </p>
      )}
      {!error && list.isPending && <p role="status">Memuat acara…</p>}
      {!error && list.data?.length === 0 && (
        <section className="grid justify-items-center gap-3 rounded-xl border border-dashed p-10 text-center">
          <CalendarDays className="mb-1 size-10 text-muted-foreground" />
          <h2 className="text-lg font-medium">
            {canCreate ? 'Belum ada acara' : 'Belum ada penugasan'}
          </h2>
          <p className="max-w-sm text-sm text-muted-foreground">
            {canCreate
              ? 'Buat acara pertama untuk membuka pendaftaran peserta.'
              : 'Minta pengelola menambahkan email akun Anda ke panitia acara.'}
          </p>
        </section>
      )}
      {!error && list.data && list.data.length > 0 && (
        <div className="flex flex-wrap gap-2" role="tablist" aria-label="Filter status acara">
          {(
            [
              ['active', 'Aktif'],
              ['archived', `Arsip (${archivedCount})`],
              ['all', 'Semua'],
            ] as const
          ).map(([value, label]) => (
            <Button
              key={value}
              role="tab"
              aria-selected={filter === value}
              variant={filter === value ? 'primary' : 'outline'}
              size="sm"
              onClick={() => setFilter(value)}
            >
              {label}
            </Button>
          ))}
        </div>
      )}
      {!error && filteredEvents?.length === 0 && Boolean(list.data?.length) && (
        <p
          role="status"
          className="rounded-xl border border-dashed p-8 text-center text-sm text-muted-foreground"
        >
          {filter === 'archived' ? 'Belum ada acara yang diarsipkan.' : 'Tidak ada acara aktif.'}
        </p>
      )}
      <div className="grid min-w-0 gap-4">
        {filteredEvents?.map((event) => (
          <EventCard
            key={event.id}
            event={event}
            open={setPanel}
            onDuplicate={() => setDuplicating(event)}
            onLifecycle={(action) => setLifecycle({ event, action })}
          />
        ))}
      </div>
      {duplicating && (
        <EventDuplicateDialog event={duplicating} onClose={() => setDuplicating(undefined)} />
      )}
      {lifecycle && (
        <EventLifecycleDialog
          event={lifecycle.event}
          action={lifecycle.action}
          onClose={() => setLifecycle(undefined)}
        />
      )}
      {panel && (panel.mode === 'create' || current) && (
        <Sheet
          open
          onOpenChange={(open) => {
            if (!open) close()
          }}
        >
          <SheetContent
            size={
              panel.mode === 'create' ||
              panel.mode === 'edit' ||
              panel.mode === 'sessions' ||
              panel.mode === 'form' ||
              panel.mode === 'attendees' ||
              panel.mode === 'waitlist' ||
              panel.mode === 'invites' ||
              panel.mode === 'whatsapp' ||
              panel.mode === 'email'
                ? 'xl'
                : 'lg'
            }
            className="overflow-y-auto data-[side=right]:w-full"
          >
            <SheetHeader className="border-b px-5 py-5 pr-14">
              <SheetTitle className="text-xl">{titles[panel.mode]}</SheetTitle>
              <SheetDescription>
                {current?.title ?? 'Atur jadwal, lokasi, dan kuota peserta.'}
              </SheetDescription>
            </SheetHeader>
            {(panel.mode === 'create' || panel.mode === 'edit') && (
              <EventForm event={current} onDone={close} />
            )}
            {panel.mode === 'sessions' && current && (
              <EventSessionsEditor event={current} onDone={close} />
            )}
            {panel.mode === 'form' && current && (
              <EventFormBuilder event={current} onDone={close} />
            )}
            {panel.mode === 'scan' && current && <CheckIn event={current} />}
            {panel.mode === 'staff' && current && <StaffForm eventId={current.id} onDone={close} />}
            {panel.mode === 'attendees' && current && <AttendeeManager event={current} />}
            {panel.mode === 'waitlist' && current && <WaitlistManager event={current} />}
            {panel.mode === 'invites' && current && <InviteManager event={current} />}
            {panel.mode === 'whatsapp' && current && (
              <EventWhatsAppTemplateEditor eventId={current.id} />
            )}
            {panel.mode === 'email' && current && <EventEmailTemplateEditor eventId={current.id} />}
          </SheetContent>
        </Sheet>
      )}
    </main>
  )
}

function EventCard({
  event,
  open,
  onDuplicate,
  onLifecycle,
}: {
  event: ManagedEvent
  open: (panel: Panel) => void
  onDuplicate: () => void
  onLifecycle: (action: LifecycleAction) => void
}) {
  const download = useMutation(adminEventQueries.download())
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
  function exportFile(format: 'csv' | 'xlsx') {
    download.mutate(
      { id: event.id, format },
      {
        onSuccess: (blob) => downloadBlob(blob, `peserta-${event.slug}.${format}`),
        onError: () => toast.error('Gagal mengunduh daftar peserta. Coba lagi.'),
      },
    )
  }
  return (
    <article className="min-w-0 rounded-2xl border bg-card shadow-xs">
      <div className="grid gap-6 p-5 lg:grid-cols-[minmax(0,1fr)_minmax(17rem,36%)] lg:items-center lg:p-6">
        <div className="min-w-0">
          <span className={statusBadgeClass(event.status)}>{labels[event.status]}</span>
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
              {date} ({event.timezone})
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
