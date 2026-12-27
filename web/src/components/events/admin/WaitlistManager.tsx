import { useMutation, useQuery } from '@tanstack/react-query'
import { Forward, RefreshCw } from 'lucide-react'
import { toast } from 'sonner'

import { Button } from '@/components/ui/button'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import type { ManagedEvent } from '@/lib/api/models/admin-event'
import type { WaitlistStatus } from '@/lib/api/models/waitlist'
import { adminEventQueries } from '@/lib/api/queries/admin-events'

const STATUS_LABELS: Record<WaitlistStatus, string> = {
  waiting: 'Menunggu',
  offered: 'Ditawarkan',
  claimed: 'Diklaim',
  expired: 'Kedaluwarsa',
  cancelled: 'Dibatalkan',
}

const STATUS_CLASSES: Record<WaitlistStatus, string> = {
  waiting: 'bg-muted text-foreground',
  offered: 'bg-amber-100 text-amber-900 dark:bg-amber-950/60 dark:text-amber-200',
  claimed: 'bg-teal-100 text-teal-900 dark:bg-teal-950/60 dark:text-teal-200',
  expired: 'bg-red-100 text-red-900 dark:bg-red-950/60 dark:text-red-200',
  cancelled: 'bg-muted text-muted-foreground',
}

function formatDateTime(value: string | null | undefined, timezone: string) {
  if (!value) return '—'
  return new Date(value).toLocaleString('id-ID', {
    timeZone: timezone,
    dateStyle: 'short',
    timeStyle: 'short',
  })
}

export function WaitlistManager({ event }: { event: ManagedEvent }) {
  const list = useQuery(adminEventQueries.waitlist(event.id))
  const advance = useMutation(adminEventQueries.advanceWaitlist(event.id))
  const entries = list.data ?? []

  function handleAdvance() {
    advance.mutate(undefined, {
      onSuccess: (res) => {
        toast.success(
          `${res.expired_count} penawaran kedaluwarsa, ${res.offered_count} tempat ditawarkan.`,
        )
      },
      onError: (err) => toast.error(axiosErrorMessage(err)),
    })
  }

  return (
    <div className="flex flex-col gap-4 px-5 pb-6">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div className="text-sm text-muted-foreground">
          Batas klaim: <strong>{event.waitlist_offer_hours ?? 24} jam</strong> · Menunggu:{' '}
          <strong>{entries.filter((e) => e.status === 'waiting').length}</strong> · Ditawarkan:{' '}
          <strong>{entries.filter((e) => e.status === 'offered').length}</strong>
        </div>
        <div className="flex items-center gap-2">
          <Button
            variant="outline"
            size="sm"
            disabled={list.isFetching}
            onClick={() => void list.refetch()}
          >
            <RefreshCw className={list.isFetching ? 'animate-spin' : ''} />
            Muat ulang
          </Button>
          <Button size="sm" disabled={advance.isPending} onClick={handleAdvance}>
            <Forward />
            {advance.isPending ? 'Memproses…' : 'Teruskan kedaluwarsa'}
          </Button>
        </div>
      </div>

      {list.error && (
        <p
          role="alert"
          className="rounded-lg border border-destructive p-3 text-sm text-destructive"
        >
          {axiosErrorMessage(list.error)}
        </p>
      )}
      {!list.error && list.isPending && (
        <p role="status" className="text-sm text-muted-foreground">
          Memuat daftar tunggu…
        </p>
      )}
      {!list.error && !list.isPending && entries.length === 0 && (
        <p className="rounded-xl border border-dashed p-8 text-center text-sm text-muted-foreground">
          Belum ada peserta di daftar tunggu.
        </p>
      )}

      {entries.length > 0 && (
        <div className="overflow-x-auto rounded-xl border">
          <table className="w-full text-left text-sm">
            <thead className="border-b bg-muted/40 text-xs text-muted-foreground">
              <tr>
                <th className="px-3 py-2.5">Antrean</th>
                <th className="px-3 py-2.5">Nama & Kontak</th>
                <th className="px-3 py-2.5">Sesi / Area</th>
                <th className="px-3 py-2.5">Status</th>
                <th className="px-3 py-2.5">Batas klaim</th>
              </tr>
            </thead>
            <tbody className="divide-y">
              {entries.map((entry) => (
                <tr key={entry.id}>
                  <td className="px-3 py-2.5 font-medium tabular-nums">
                    {entry.status === 'waiting' && entry.position ? `#${entry.position}` : '—'}
                  </td>
                  <td className="px-3 py-2.5">
                    <div className="font-medium wrap-anywhere">{entry.name}</div>
                    <div className="text-xs text-muted-foreground wrap-anywhere">{entry.email}</div>
                    {entry.phone && (
                      <div className="text-xs text-muted-foreground">{entry.phone}</div>
                    )}
                  </td>
                  <td className="px-3 py-2.5 text-xs text-muted-foreground">
                    <div>{entry.session_title || 'Semua sesi'}</div>
                    {entry.area && <div className="capitalize">{entry.area}</div>}
                  </td>
                  <td className="px-3 py-2.5">
                    <span
                      className={`inline-flex rounded-full px-2 py-0.5 text-xs font-medium ${STATUS_CLASSES[entry.status]}`}
                    >
                      {STATUS_LABELS[entry.status]}
                    </span>
                  </td>
                  <td className="px-3 py-2.5 text-xs text-muted-foreground tabular-nums">
                    {formatDateTime(entry.offer_expires_at, event.timezone)}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  )
}
