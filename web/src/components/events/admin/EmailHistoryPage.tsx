import { useMutation, useQuery } from '@tanstack/react-query'
import { Link } from '@tanstack/react-router'
import { ChevronLeft, ChevronRight, RefreshCw, RotateCw, Search } from 'lucide-react'
import { useState } from 'react'
import { toast } from 'sonner'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import type { EmailJob, EmailJobKind, EmailJobStatus } from '@/lib/api/models/email'
import { queries } from '@/lib/api/queries'
import { adminEventQueries } from '@/lib/api/queries/admin-events'
import { emailQueries } from '@/lib/api/queries/email'
import { PERMISSIONS } from '@/lib/constants/permissions'
import { hasPermission } from '@/lib/permissions'
import {
  EMAIL_JOB_KIND_OPTIONS,
  EMAIL_JOB_STATUS_LABELS,
  EMAIL_JOB_STATUS_OPTIONS,
  EMAIL_JOB_STATUS_VARIANTS,
  formatEmailJobKind,
  formatEmailJobTime,
} from '@/lib/email-job-labels'

const PAGE_SIZE = 20
const ALL_VALUE = '__all__'

export function EmailHistoryPage() {
  const profile = useQuery(queries.auth.profile())
  const user = profile.data?.data
  const canViewAll = hasPermission(user, PERMISSIONS.REPORTS_VIEW)
  const canRetryGlobal = hasPermission(user, PERMISSIONS.COMMS_SEND)
  const eventsQuery = useQuery(adminEventQueries.list(user?.id))
  const managedEvents = (eventsQuery.data ?? []).filter((event) => event.role === 'manager')
  const allowed = canViewAll || managedEvents.length > 0
  // Same rule as the retry routes: global comms.send, or manager of the job's event.
  const managedEventIds = new Set(managedEvents.map((event) => event.id))

  const [status, setStatus] = useState<EmailJobStatus | undefined>()
  const [kind, setKind] = useState<EmailJobKind | undefined>()
  const [eventId, setEventId] = useState('')
  const [searchInput, setSearchInput] = useState('')
  const [search, setSearch] = useState('')
  const [offset, setOffset] = useState(0)

  const historyQuery = useQuery({
    ...emailQueries.history({
      status,
      kind,
      event_id: eventId || undefined,
      q: search || undefined,
      limit: PAGE_SIZE,
      offset,
    }),
    enabled: allowed,
  })

  const retryMutation = useMutation({
    ...emailQueries.retryAnyJob(),
    onSuccess: (job) => {
      toast.success(`Email ke ${job.recipient} dijadwalkan ulang.`)
    },
    onError: (err) => toast.error(axiosErrorMessage(err)),
  })

  function handleSearchSubmit(e: React.FormEvent) {
    e.preventDefault()
    setOffset(0)
    setSearch(searchInput.trim())
  }

  function resetFilters() {
    setStatus(undefined)
    setKind(undefined)
    setEventId('')
    setSearchInput('')
    setSearch('')
    setOffset(0)
  }

  if (profile.isPending || eventsQuery.isPending) {
    return (
      <p role="status" className="p-5 text-sm text-muted-foreground">
        Memuat riwayat pengiriman email…
      </p>
    )
  }

  if (!allowed) {
    return (
      <main className="mx-auto grid max-w-xl justify-items-start gap-3 p-5">
        <p role="alert" className="text-sm text-destructive">
          Hanya administrator utama atau pengelola acara yang dapat melihat riwayat pengiriman
          email.
        </p>
        <Link className="text-sm underline" to="/dashboard">
          Kembali ke acara saya
        </Link>
      </main>
    )
  }

  const page = historyQuery.data
  const items = page?.items ?? []
  const total = page?.total ?? 0
  const hasFilters = Boolean(status || kind || eventId || search)
  const rangeStart = total === 0 ? 0 : offset + 1
  const rangeEnd = Math.min(offset + items.length, total)
  const hasPrev = offset > 0
  const hasNext = offset + PAGE_SIZE < total

  return (
    <main className="mx-auto grid w-full max-w-6xl min-w-0 gap-6 py-3 md:px-5 md:py-6">
      <header className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight sm:text-3xl">
            Riwayat Pengiriman Email
          </h1>
          <p className="mt-1 text-sm text-muted-foreground">
            Pantau status, jumlah percobaan, jadwal berikutnya, dan alasan kegagalan pengiriman
            email.
          </p>
        </div>
        <Button
          type="button"
          variant="outline"
          disabled={historyQuery.isFetching}
          onClick={() => void historyQuery.refetch()}
        >
          <RefreshCw className={historyQuery.isFetching ? 'animate-spin' : ''} />
          Muat ulang
        </Button>
      </header>

      <section className="grid gap-3 rounded-2xl border bg-card p-4 shadow-xs">
        <div className="flex flex-wrap gap-1.5" role="tablist" aria-label="Filter status email">
          {EMAIL_JOB_STATUS_OPTIONS.map(([value, label]) => (
            <Button
              key={label}
              type="button"
              role="tab"
              aria-selected={status === value}
              variant={status === value ? 'primary' : 'outline'}
              size="sm"
              onClick={() => {
                setStatus(value)
                setOffset(0)
              }}
            >
              {label}
            </Button>
          ))}
        </div>

        <div className="grid gap-3 md:grid-cols-[minmax(0,1fr)_minmax(0,1fr)_minmax(0,1.4fr)]">
          <label className="grid gap-1 text-xs font-medium text-muted-foreground">
            Jenis email
            <Select
              value={kind ?? ALL_VALUE}
              onValueChange={(value) => {
                setKind(value === ALL_VALUE ? undefined : (value as EmailJobKind))
                setOffset(0)
              }}
            >
              <SelectTrigger>
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value={ALL_VALUE}>Semua jenis</SelectItem>
                {EMAIL_JOB_KIND_OPTIONS.map(([value, label]) => (
                  <SelectItem key={value} value={value}>
                    {label}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </label>

          <label className="grid gap-1 text-xs font-medium text-muted-foreground">
            Acara
            <Select
              value={eventId || ALL_VALUE}
              onValueChange={(value) => {
                setEventId(value === ALL_VALUE ? '' : value)
                setOffset(0)
              }}
            >
              <SelectTrigger>
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value={ALL_VALUE}>Semua acara</SelectItem>
                {managedEvents.map((event) => (
                  <SelectItem key={event.id} value={event.id}>
                    {event.title}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </label>

          <form onSubmit={handleSearchSubmit} className="grid gap-1 text-xs font-medium">
            <label htmlFor="email-history-search" className="text-muted-foreground">
              Cari penerima
            </label>
            <div className="flex gap-2">
              <Input
                id="email-history-search"
                type="search"
                maxLength={120}
                value={searchInput}
                onChange={(e) => setSearchInput(e.target.value)}
                placeholder="email@contoh.com"
              />
              <Button type="submit" variant="outline">
                <Search />
                Cari
              </Button>
            </div>
          </form>
        </div>

        {hasFilters && (
          <div className="flex justify-end">
            <Button type="button" variant="ghost" size="sm" onClick={resetFilters}>
              Reset filter
            </Button>
          </div>
        )}
      </section>

      {historyQuery.isPending && (
        <p role="status" className="text-sm text-muted-foreground">
          Memuat data pengiriman email…
        </p>
      )}
      {historyQuery.isError && (
        <p
          role="alert"
          className="rounded-xl border border-destructive p-4 text-sm text-destructive"
        >
          Gagal memuat riwayat email: {axiosErrorMessage(historyQuery.error)}
        </p>
      )}
      {!historyQuery.isPending && !historyQuery.isError && items.length === 0 && (
        <p className="rounded-xl border border-dashed p-8 text-center text-sm text-muted-foreground">
          {hasFilters
            ? 'Tidak ada riwayat pengiriman yang cocok dengan filter.'
            : 'Belum ada riwayat pengiriman email.'}
        </p>
      )}

      {items.length > 0 && (
        <section className="grid gap-2">
          {items.map((job) => (
            <EmailHistoryRow
              key={job.id}
              job={job}
              canRetry={
                (job.status === 'failed' || job.status === 'pending') &&
                (canRetryGlobal || managedEventIds.has(job.event_id ?? ''))
              }
              retrying={retryMutation.isPending}
              onRetry={() => retryMutation.mutate(job)}
            />
          ))}
        </section>
      )}

      {total > 0 && (
        <footer className="flex flex-wrap items-center justify-between gap-3 border-t pt-4 text-sm">
          <p className="text-muted-foreground tabular-nums">
            Menampilkan {rangeStart}–{rangeEnd} dari {total} email
          </p>
          <div className="flex gap-2">
            <Button
              type="button"
              variant="outline"
              size="sm"
              disabled={!hasPrev || historyQuery.isFetching}
              onClick={() => setOffset(Math.max(0, offset - PAGE_SIZE))}
            >
              <ChevronLeft />
              Sebelumnya
            </Button>
            <Button
              type="button"
              variant="outline"
              size="sm"
              disabled={!hasNext || historyQuery.isFetching}
              onClick={() => setOffset(offset + PAGE_SIZE)}
            >
              Berikutnya
              <ChevronRight />
            </Button>
          </div>
        </footer>
      )}
    </main>
  )
}

function EmailHistoryRow({
  job,
  canRetry,
  retrying,
  onRetry,
}: {
  job: EmailJob
  canRetry: boolean
  retrying: boolean
  onRetry: () => void
}) {
  return (
    <article className="flex flex-wrap items-start justify-between gap-3 rounded-xl border bg-card p-4 text-sm shadow-xs">
      <div className="grid min-w-0 gap-1">
        <div className="flex flex-wrap items-center gap-2">
          <Badge variant={EMAIL_JOB_STATUS_VARIANTS[job.status]} appearance="light" size="sm">
            {EMAIL_JOB_STATUS_LABELS[job.status]}
          </Badge>
          <span className="font-medium wrap-anywhere">{job.recipient}</span>
          <span className="text-xs text-muted-foreground tabular-nums">
            ({job.attempts}/{job.max_attempts} percobaan)
          </span>
        </div>
        <p className="text-xs text-muted-foreground wrap-anywhere">
          {job.subject} · {formatEmailJobKind(job.kind)}
          {job.event_title ? ` · ${job.event_title}` : ' · Sistem'}
        </p>
        <p className="text-xs text-muted-foreground">
          {job.status === 'sent'
            ? `Terkirim: ${formatEmailJobTime(job.sent_at)}`
            : `Jadwal berikutnya: ${formatEmailJobTime(job.next_attempt_at)}`}
        </p>
        {job.last_error && (
          <p className="text-xs text-destructive wrap-anywhere">Error: {job.last_error}</p>
        )}
      </div>
      {canRetry && (
        <Button type="button" variant="outline" size="sm" disabled={retrying} onClick={onRetry}>
          <RotateCw />
          Coba ulang
        </Button>
      )}
    </article>
  )
}
