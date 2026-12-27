import { useMutation, useQuery } from '@tanstack/react-query'
import { RefreshCw, RotateCw } from 'lucide-react'
import { useState } from 'react'
import { toast } from 'sonner'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import type { EmailJob, EmailJobStatus } from '@/lib/api/models/email'
import { emailQueries } from '@/lib/api/queries/email'

const statusLabels: Record<EmailJobStatus, string> = {
  pending: 'Menunggu',
  processing: 'Memproses',
  sent: 'Terkirim',
  failed: 'Gagal',
}

const statusVariants: Record<EmailJobStatus, 'secondary' | 'warning' | 'success' | 'destructive'> =
  {
    pending: 'secondary',
    processing: 'warning',
    sent: 'success',
    failed: 'destructive',
  }

function formatDateTime(value?: string | null) {
  if (!value) return '—'
  return new Date(value).toLocaleString('id-ID', {
    dateStyle: 'medium',
    timeStyle: 'short',
  })
}

export function EmailQueuePanel({ eventId }: { eventId?: string }) {
  const [status, setStatus] = useState<EmailJobStatus | undefined>()
  const globalQuery = useQuery({ ...emailQueries.jobs(status), enabled: !eventId })
  const eventQuery = useQuery({
    ...emailQueries.eventJobs(eventId ?? '', status),
    enabled: Boolean(eventId),
  })
  const query = eventId ? eventQuery : globalQuery

  const retryGlobal = useMutation(emailQueries.retryJob())
  const retryEvent = useMutation(emailQueries.retryEventJob(eventId ?? ''))
  const retry = eventId ? retryEvent : retryGlobal

  function handleRetry(job: EmailJob) {
    if (retry.isPending) return
    retry.mutate(job.id, {
      onSuccess: () => toast.success(`Email ke ${job.recipient} dijadwalkan ulang.`),
      onError: (err) => toast.error(axiosErrorMessage(err)),
    })
  }

  return (
    <div className="grid min-w-0 gap-4">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div className="flex flex-wrap gap-1.5" role="tablist" aria-label="Filter status antrean">
          {(
            [
              [undefined, 'Semua'],
              ['pending', 'Menunggu'],
              ['processing', 'Memproses'],
              ['sent', 'Terkirim'],
              ['failed', 'Gagal'],
            ] as const
          ).map(([value, label]) => (
            <Button
              key={label}
              type="button"
              role="tab"
              aria-selected={status === value}
              variant={status === value ? 'primary' : 'outline'}
              size="sm"
              onClick={() => setStatus(value)}
            >
              {label}
            </Button>
          ))}
        </div>
        <Button
          type="button"
          variant="outline"
          size="sm"
          disabled={query.isFetching}
          onClick={() => void query.refetch()}
        >
          <RefreshCw className={query.isFetching ? 'animate-spin' : ''} />
          Muat ulang
        </Button>
      </div>

      {query.isPending && <p className="text-sm text-muted-foreground">Memuat antrean email…</p>}
      {query.isError && (
        <p role="alert" className="text-sm text-destructive">
          Gagal memuat antrean email: {axiosErrorMessage(query.error)}
        </p>
      )}
      {query.data && query.data.length === 0 && (
        <p className="rounded-xl border border-dashed p-6 text-center text-sm text-muted-foreground">
          Belum ada antrean pengiriman email.
        </p>
      )}
      {query.data && query.data.length > 0 && (
        <div className="grid gap-2">
          {query.data.map((job) => (
            <article
              key={job.id}
              className="flex flex-wrap items-start justify-between gap-3 rounded-xl border p-3.5 text-sm"
            >
              <div className="grid min-w-0 gap-1">
                <div className="flex flex-wrap items-center gap-2">
                  <Badge variant={statusVariants[job.status]} appearance="light" size="sm">
                    {statusLabels[job.status]}
                  </Badge>
                  <span className="font-medium wrap-anywhere">{job.recipient}</span>
                  <span className="text-xs text-muted-foreground tabular-nums">
                    ({job.attempts}/{job.max_attempts} percobaan)
                  </span>
                </div>
                <p className="text-xs text-muted-foreground wrap-anywhere">
                  {job.subject} · {job.kind}
                </p>
                <p className="text-xs text-muted-foreground">
                  {job.status === 'sent'
                    ? `Terkirim: ${formatDateTime(job.sent_at)}`
                    : `Jadwal berikutnya: ${formatDateTime(job.next_attempt_at)}`}
                </p>
                {job.last_error && (
                  <p className="text-xs text-destructive wrap-anywhere">Error: {job.last_error}</p>
                )}
              </div>
              {(job.status === 'failed' || job.status === 'pending') && (
                <Button
                  type="button"
                  variant="outline"
                  size="sm"
                  disabled={retry.isPending}
                  onClick={() => handleRetry(job)}
                >
                  <RotateCw />
                  Coba ulang
                </Button>
              )}
            </article>
          ))}
        </div>
      )}
    </div>
  )
}
