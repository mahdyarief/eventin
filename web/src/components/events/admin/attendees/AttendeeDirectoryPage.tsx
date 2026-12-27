import { useQuery } from '@tanstack/react-query'
import { ChevronLeft, ChevronRight, RefreshCw, Search, ShieldAlert, Users } from 'lucide-react'
import { useState } from 'react'

import { AttendeeHistorySheet } from '@/components/events/admin/attendees/AttendeeHistorySheet'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { useDebounce } from '@/hooks/use-debounce'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import { queries } from '@/lib/api/queries'
import { adminEventQueries } from '@/lib/api/queries/admin-events'
import { attendeeQueries } from '@/lib/api/queries/attendees'

const PAGE_SIZE = 25
const ALL_EVENTS = 'all'

function formatDate(value: string) {
  return new Date(value).toLocaleDateString('id-ID', {
    dateStyle: 'medium',
  })
}

export function AttendeeDirectoryPage() {
  const profile = useQuery(queries.auth.profile())
  const user = profile.data?.data
  const eventsQuery = useQuery(adminEventQueries.list(user?.id))
  const manageableEvents = (eventsQuery.data ?? []).filter((event) => event.role === 'manager')

  const [searchInput, setSearchInput] = useState('')
  const [eventFilter, setEventFilter] = useState(ALL_EVENTS)
  const [offset, setOffset] = useState(0)
  const [selectedEmail, setSelectedEmail] = useState<string>()

  const search = useDebounce({ value: searchInput, delay: 300 })
  const activeEventId = eventFilter === ALL_EVENTS ? undefined : eventFilter
  const directory = useQuery(
    attendeeQueries.directory({
      q: search,
      eventId: activeEventId,
      limit: PAGE_SIZE,
      offset,
    }),
  )

  const items = directory.data?.items ?? []
  const total = directory.data?.total ?? 0
  const hasPrev = offset > 0
  const hasNext = offset + PAGE_SIZE < total
  const error = profile.error ?? directory.error
  const status = (error as { response?: { status?: number } } | null)?.response?.status
  const isForbidden = status === 403

  function handleSearchChange(value: string) {
    setSearchInput(value)
    setOffset(0)
  }

  function handleEventChange(value: string) {
    setEventFilter(value)
    setOffset(0)
  }

  return (
    <main className="mx-auto grid w-full max-w-6xl min-w-0 gap-6 py-3 md:px-5 md:py-6">
      <header className="flex flex-wrap items-start justify-between gap-4">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight sm:text-3xl">Direktori jamaah</h1>
          <p className="mt-1 text-sm text-muted-foreground">
            Menampilkan ringkasan jamaah dari acara yang Anda kelola sebagai pengelola.
          </p>
        </div>
        <Button
          variant="outline"
          size="icon"
          aria-label="Perbarui direktori jamaah"
          disabled={directory.isFetching}
          onClick={() => (profile.error ? profile.refetch() : directory.refetch())}
        >
          <RefreshCw className={directory.isFetching ? 'animate-spin' : ''} />
        </Button>
      </header>

      {isForbidden && (
        <section
          role="alert"
          className="grid justify-items-center gap-3 rounded-xl border border-dashed p-10 text-center"
        >
          <ShieldAlert className="size-10 text-muted-foreground" />
          <h2 className="text-lg font-medium">Akses terbatas</h2>
          <p className="max-w-md text-sm text-muted-foreground">
            Direktori jamaah lintas acara hanya tersedia bagi admin utama atau pengelola acara.
          </p>
        </section>
      )}

      {!isForbidden && (
        <>
          <div className="flex flex-wrap items-center gap-3">
            <div className="relative min-w-[16rem] flex-1">
              <Search className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground" />
              <Input
                value={searchInput}
                onChange={(e) => handleSearchChange(e.target.value)}
                placeholder="Cari nama, email, atau nomor WhatsApp…"
                className="pl-9"
              />
            </div>
            <Select value={eventFilter} onValueChange={handleEventChange}>
              <SelectTrigger className="w-full sm:w-64" aria-label="Filter acara">
                <SelectValue placeholder="Semua acara yang dikelola" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value={ALL_EVENTS}>Semua acara yang dikelola</SelectItem>
                {manageableEvents.map((event) => (
                  <SelectItem key={event.id} value={event.id}>
                    {event.title}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>

          {error && (
            <p
              role="alert"
              className="rounded-lg border border-destructive p-4 text-sm text-destructive"
            >
              {axiosErrorMessage(error)}
            </p>
          )}

          {!error && directory.isPending && <p role="status">Memuat direktori jamaah…</p>}

          {!error && !directory.isPending && items.length === 0 && (
            <section className="grid justify-items-center gap-3 rounded-xl border border-dashed p-10 text-center">
              <Users className="size-10 text-muted-foreground" />
              <h2 className="text-lg font-medium">Belum ada data jamaah</h2>
              <p className="max-w-sm text-sm text-muted-foreground">
                Tidak ada jamaah yang sesuai dengan pencarian atau filter acara saat ini.
              </p>
            </section>
          )}

          {!error && items.length > 0 && (
            <div className="overflow-x-auto rounded-xl border bg-card">
              <table className="w-full min-w-[46rem] border-collapse text-left text-sm">
                <thead className="border-b bg-muted/40 text-xs font-medium text-muted-foreground uppercase">
                  <tr>
                    <th className="px-4 py-3">Jamaah</th>
                    <th className="px-4 py-3">WhatsApp</th>
                    <th className="px-4 py-3 text-right">Acara</th>
                    <th className="px-4 py-3 text-right">Hadir</th>
                    <th className="px-4 py-3 text-right">Dicabut</th>
                    <th className="px-4 py-3">Terakhir daftar</th>
                    <th className="px-4 py-3 text-right">Aksi</th>
                  </tr>
                </thead>
                <tbody className="divide-y">
                  {items.map((person) => (
                    <tr key={person.email} className="hover:bg-muted/20">
                      <td className="px-4 py-3">
                        <div className="font-medium wrap-anywhere">{person.name}</div>
                        <div className="text-xs text-muted-foreground wrap-anywhere">
                          {person.email}
                        </div>
                      </td>
                      <td className="px-4 py-3 tabular-nums">{person.phone || '—'}</td>
                      <td className="px-4 py-3 text-right tabular-nums">
                        {person.total_registrations}
                      </td>
                      <td className="px-4 py-3 text-right tabular-nums">
                        {person.checked_in_count}
                      </td>
                      <td className="px-4 py-3 text-right tabular-nums">{person.revoked_count}</td>
                      <td className="px-4 py-3 text-xs text-muted-foreground tabular-nums">
                        {formatDate(person.last_registered_at)}
                      </td>
                      <td className="px-4 py-3 text-right">
                        <Button
                          variant="outline"
                          size="sm"
                          onClick={() => setSelectedEmail(person.email)}
                        >
                          Riwayat
                        </Button>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}

          {!error && total > 0 && (
            <footer className="flex flex-wrap items-center justify-between gap-3 text-sm text-muted-foreground">
              <span>
                Menampilkan {offset + 1}–{Math.min(offset + items.length, total)} dari {total}{' '}
                jamaah
              </span>
              <div className="flex items-center gap-2">
                <Button
                  variant="outline"
                  size="sm"
                  disabled={!hasPrev}
                  onClick={() => setOffset(Math.max(offset - PAGE_SIZE, 0))}
                >
                  <ChevronLeft />
                  Sebelumnya
                </Button>
                <Button
                  variant="outline"
                  size="sm"
                  disabled={!hasNext}
                  onClick={() => setOffset(offset + PAGE_SIZE)}
                >
                  Berikutnya
                  <ChevronRight />
                </Button>
              </div>
            </footer>
          )}
        </>
      )}

      <AttendeeHistorySheet email={selectedEmail} onClose={() => setSelectedEmail(undefined)} />
    </main>
  )
}
