import { useQuery } from '@tanstack/react-query'
import { Link } from '@tanstack/react-router'
import { CalendarDays, Mail, Plus, RefreshCw, Users } from 'lucide-react'
import { useState } from 'react'

import { AttendanceMonitorPanel } from '@/components/events/admin/AttendanceMonitorPanel'
import AttendeeManager from '@/components/events/admin/attendees/AttendeeManager'
import CheckIn from '@/components/events/admin/CheckIn'
import { EventEmailTemplateEditor } from '@/components/events/admin/EmailTemplateEditor'
import { EventCard, type DashboardPanel } from '@/components/events/admin/EventCard'
import { EventConsumptionPanel } from '@/components/events/admin/EventConsumptionPanel'
import { EventDuplicateDialog } from '@/components/events/admin/EventDuplicateDialog'
import EventForm from '@/components/events/admin/EventForm'
import { EventFormBuilder } from '@/components/events/admin/EventFormBuilder'
import {
  EventLifecycleDialog,
  type LifecycleAction,
} from '@/components/events/admin/EventLifecycleDialog'
import { EventReportsPanel } from '@/components/events/admin/EventReportsPanel'
import { EventMaterialsPanel } from '@/components/events/admin/EventMaterialsPanel'
import { EventSessionsEditor } from '@/components/events/admin/EventSessionsEditor'
import { InviteManager } from '@/components/events/admin/InviteManager'
import StaffForm from '@/components/events/admin/StaffForm'
import { VolunteerManager } from '@/components/events/admin/volunteers/VolunteerManager'
import { WaitlistManager } from '@/components/events/admin/WaitlistManager'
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
  materials: 'Materi kajian',
  form: 'Formulir pendaftaran',
  scan: 'Check-in peserta',
  staff: 'Atur akses panitia',
  volunteers: 'Relawan & jadwal giliran',
  attendees: 'Kelola peserta',
  monitor: 'Monitor kehadiran',
  consumption: 'Rekap konsumsi',
  reports: 'Laporan & statistik',
  waitlist: 'Daftar tunggu',
  invites: 'Undangan privat',
  whatsapp: 'Templat WhatsApp',
  email: 'Templat & antrean email',
}

type Filter = 'active' | 'archived' | 'all'

export function Dashboard() {
  const profile = useQuery(queries.auth.profile())
  const user = profile.data?.data
  const canCreate = user?.role === ROLES.SUPER_USER
  const list = useQuery(adminEventQueries.list(user?.id))
  const canOpenDirectory =
    canCreate || (list.data?.some((event) => event.role === 'manager') ?? false)
  const [panel, setPanel] = useState<DashboardPanel>()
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
              panel.mode === 'materials' ||
              panel.mode === 'form' ||
              panel.mode === 'volunteers' ||
              panel.mode === 'attendees' ||
              panel.mode === 'monitor' ||
              panel.mode === 'consumption' ||
              panel.mode === 'reports' ||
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
            {panel.mode === 'materials' && current && <EventMaterialsPanel event={current} />}
            {panel.mode === 'form' && current && (
              <EventFormBuilder event={current} onDone={close} />
            )}
            {panel.mode === 'scan' && current && <CheckIn event={current} />}
            {panel.mode === 'staff' && current && <StaffForm eventId={current.id} onDone={close} />}
            {panel.mode === 'volunteers' && current && <VolunteerManager event={current} />}
            {panel.mode === 'attendees' && current && <AttendeeManager event={current} />}
            {panel.mode === 'monitor' && current && <AttendanceMonitorPanel event={current} />}
            {panel.mode === 'consumption' && current && <EventConsumptionPanel event={current} />}
            {panel.mode === 'reports' && current && <EventReportsPanel event={current} />}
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
