import { useQuery, useMutation } from '@tanstack/react-query'
import { Link } from '@tanstack/react-router'
import {
  CalendarDays,
  Download,
  ExternalLink,
  MapPin,
  Pencil,
  Plus,
  RefreshCw,
  ScanLine,
  UserRoundPlus,
  Users,
} from 'lucide-react'
import { useState } from 'react'
import { toast } from 'sonner'

import AttendeeManager from '@/components/events/admin/attendees/AttendeeManager'
import CheckIn from '@/components/events/admin/CheckIn'
import { downloadBlob } from '@/components/events/admin/download-blob'
import EventForm from '@/components/events/admin/EventForm'
import StaffForm from '@/components/events/admin/StaffForm'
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
  scan: 'Check-in peserta',
  staff: 'Atur akses panitia',
  attendees: 'Kelola peserta',
}
type Panel = { mode: 'create' } | { mode: 'edit' | 'scan' | 'staff' | 'attendees'; id: string }
const labels = { draft: 'Draf', published: 'Terbit', closed: 'Pendaftaran ditutup' }

export function Dashboard() {
  const profile = useQuery(queries.auth.profile())
  const user = profile.data?.data
  const canCreate = user?.role === ROLES.SUPER_USER
  const list = useQuery(adminEventQueries.list(user?.id))
  const canOpenDirectory =
    canCreate || (list.data?.some((event) => event.role === 'manager') ?? false)
  const [panel, setPanel] = useState<Panel>()
  const current =
    panel && panel.mode !== 'create' ? list.data?.find((event) => event.id === panel.id) : undefined
  const close = () => setPanel(undefined)
  const error = profile.error ?? list.error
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
            <Button asChild variant="outline">
              <Link to="/attendees">
                <Users />
                Direktori jamaah
              </Link>
            </Button>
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
      <div className="grid min-w-0 gap-4">
        {list.data?.map((event) => (
          <EventCard key={event.id} event={event} open={setPanel} />
        ))}
      </div>
      {panel && (panel.mode === 'create' || current) && (
        <Sheet
          open
          onOpenChange={(open) => {
            if (!open) close()
          }}
        >
          <SheetContent
            size={
              panel.mode === 'create' || panel.mode === 'edit' || panel.mode === 'attendees'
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
            {panel.mode === 'scan' && current && <CheckIn event={current} />}
            {panel.mode === 'staff' && current && <StaffForm eventId={current.id} onDone={close} />}
            {panel.mode === 'attendees' && current && <AttendeeManager event={current} />}
          </SheetContent>
        </Sheet>
      )}
    </main>
  )
}

function EventCard({ event, open }: { event: ManagedEvent; open: (panel: Panel) => void }) {
  const download = useMutation(adminEventQueries.download())
  const manager = event.role === 'manager'
  const published = event.status !== 'draft'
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
          <span
            className={
              event.status === 'published'
                ? 'rounded-full bg-teal-100 px-2.5 py-1 text-xs font-medium text-teal-900'
                : 'rounded-full bg-muted px-2.5 py-1 text-xs font-medium'
            }
          >
            {labels[event.status]}
          </span>
          <h2 className="mt-3 mb-2 text-xl font-semibold tracking-tight wrap-anywhere">
            {event.title}
          </h2>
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
          </p>
        </div>
      </div>
      <footer className="flex flex-wrap items-center gap-2 border-t px-4 py-3">
        {manager && (
          <>
            <Button variant="ghost" onClick={() => open({ mode: 'attendees', id: event.id })}>
              <Users />
              Peserta
            </Button>
            <Button variant="ghost" onClick={() => open({ mode: 'edit', id: event.id })}>
              <Pencil />
              Ubah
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
          </>
        )}
        {published && (
          <>
            <Button asChild variant="ghost">
              <a href={`/e/${event.slug}`} target="_blank" rel="noreferrer">
                <ExternalLink />
                Lihat acara
              </a>
            </Button>
            <Button
              className="w-full bg-teal-800 text-white hover:bg-teal-900 sm:ml-auto sm:w-auto"
              onClick={() => open({ mode: 'scan', id: event.id })}
            >
              <ScanLine />
              Check-in
            </Button>
          </>
        )}
      </footer>
    </article>
  )
}
