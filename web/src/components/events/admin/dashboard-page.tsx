import { useQuery } from '@tanstack/react-query'
import { Link } from '@tanstack/react-router'
import { CalendarDays, Plus, RefreshCw } from 'lucide-react'
import { useState } from 'react'

import { EventCard } from '@/components/events/admin/EventCard'
import { EventDuplicateDialog } from '@/components/events/admin/EventDuplicateDialog'
import {
  EventLifecycleDialog,
  type LifecycleAction,
} from '@/components/events/admin/EventLifecycleDialog'
import { Button } from '@/components/ui/button'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import type { ManagedEvent } from '@/lib/api/models/admin-event'
import { queries } from '@/lib/api/queries'
import { adminEventQueries } from '@/lib/api/queries/admin-events'
import { PERMISSIONS } from '@/lib/constants/permissions'
import { hasPermission } from '@/lib/permissions'

type Filter = 'active' | 'archived' | 'all'

export function Dashboard() {
  const profile = useQuery(queries.auth.profile())
  const user = profile.data?.data
  const canCreate = hasPermission(user, PERMISSIONS.EVENTS_CREATE)
  const list = useQuery(adminEventQueries.list(user?.id))
  const [filter, setFilter] = useState<Filter>('active')
  const [lifecycle, setLifecycle] = useState<{ event: ManagedEvent; action: LifecycleAction }>()
  const [duplicating, setDuplicating] = useState<ManagedEvent>()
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
          {canCreate && (
            <Button asChild>
              <Link to="/events/new">
                <Plus />
                Buat acara
              </Link>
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
    </main>
  )
}
