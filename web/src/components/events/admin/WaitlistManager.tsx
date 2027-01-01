import { useMutation, useQuery } from '@tanstack/react-query'
import { Forward, RefreshCw } from 'lucide-react'
import { toast } from 'sonner'

import { Button } from '@/components/ui/button'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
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
  offered: 'bg-warning-soft text-warning',
  claimed: 'bg-success-soft text-success',
  expired: 'bg-destructive-soft text-destructive',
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
        <Table className="min-w-[34rem]">
          <TableHeader>
            <TableRow>
              <TableHead>Antrean</TableHead>
              <TableHead>Nama & Kontak</TableHead>
              <TableHead>Sesi / Area</TableHead>
              <TableHead>Status</TableHead>
              <TableHead>Batas klaim</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {entries.map((entry) => (
              <TableRow key={entry.id}>
                <TableCell className="font-medium tabular-nums">
                  {entry.status === 'waiting' && entry.position ? `#${entry.position}` : '—'}
                </TableCell>
                <TableCell>
                  <div className="font-medium wrap-anywhere">{entry.name}</div>
                  <div className="text-xs text-muted-foreground wrap-anywhere">{entry.email}</div>
                  {entry.phone && (
                    <div className="text-xs text-muted-foreground">{entry.phone}</div>
                  )}
                </TableCell>
                <TableCell className="text-xs text-muted-foreground">
                  <div>{entry.session_title || 'Semua sesi'}</div>
                  {entry.area && <div className="capitalize">{entry.area}</div>}
                </TableCell>
                <TableCell>
                  <span
                    className={`inline-flex rounded-full px-2 py-0.5 text-xs font-medium ${STATUS_CLASSES[entry.status]}`}
                  >
                    {STATUS_LABELS[entry.status]}
                  </span>
                </TableCell>
                <TableCell className="text-xs text-muted-foreground tabular-nums">
                  {formatDateTime(entry.offer_expires_at, event.timezone)}
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      )}
    </div>
  )
}
