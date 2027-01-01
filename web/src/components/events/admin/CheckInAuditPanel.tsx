import { useQuery } from '@tanstack/react-query'
import { ChevronLeft, ChevronRight, RefreshCw } from 'lucide-react'
import { useState } from 'react'

import EmptyState from '@/components/block/common/empty-state'
import { LoadingState } from '@/components/block/common/loading-state'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import type { CheckInAuditAction, ManagedEvent } from '@/lib/api/models/admin-event'
import { adminEventQueries } from '@/lib/api/queries/admin-events'

const pageSize = 20
const ALL_VALUE = '__all__'

const actionMeta: Record<
  CheckInAuditAction,
  { label: string; variant: 'destructive' | 'warning' | 'outline' | 'success' }
> = {
  undo: { label: 'Undo', variant: 'destructive' },
  correction: { label: 'Koreksi', variant: 'warning' },
  check_out: { label: 'Check-out', variant: 'outline' },
  reentry: { label: 'Masuk kembali', variant: 'success' },
}

export default function CheckInAuditPanel({ event }: { event: ManagedEvent }) {
  const [action, setAction] = useState<CheckInAuditAction | ''>('')
  const [offset, setOffset] = useState(0)

  const audit = useQuery(
    adminEventQueries.checkInAuditLogs(event.id, {
      action: action || undefined,
      limit: pageSize,
      offset,
    }),
  )

  const items = audit.data?.items ?? []
  const total = audit.data?.total ?? 0
  const hasPrev = offset > 0
  const hasNext = offset + pageSize < total

  return (
    <div className="grid gap-4">
      <div className="flex flex-wrap items-end justify-between gap-3 rounded-lg border bg-muted/30 p-3">
        <label className="grid gap-1 text-sm font-medium">
          Jenis tindakan
          <Select
            value={action || ALL_VALUE}
            onValueChange={(value) => {
              setAction(value === ALL_VALUE ? '' : (value as CheckInAuditAction))
              setOffset(0)
            }}
          >
            <SelectTrigger className="min-w-44 font-normal">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value={ALL_VALUE}>Semua tindakan</SelectItem>
              {(Object.keys(actionMeta) as CheckInAuditAction[]).map((key) => (
                <SelectItem key={key} value={key}>
                  {actionMeta[key].label}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </label>
        <Button
          type="button"
          variant="outline"
          size="sm"
          disabled={audit.isFetching}
          onClick={() => audit.refetch()}
        >
          <RefreshCw className={audit.isFetching ? 'animate-spin' : ''} />
          Muat ulang
        </Button>
      </div>

      <p className="text-sm text-muted-foreground">Total catatan audit: {total}</p>

      {audit.isPending && <LoadingState label="Memuat audit…" />}
      {audit.error && (
        <p role="alert" className="text-sm text-destructive">
          {axiosErrorMessage(audit.error)}
        </p>
      )}
      {!audit.isPending && !audit.error && items.length === 0 && (
        <EmptyState framed title="Belum ada catatan koreksi, check-out, atau masuk kembali" />
      )}

      {items.length > 0 && (
        <ul className="grid gap-2">
          {items.map((item) => {
            const meta = actionMeta[item.action] ?? { label: item.action, variant: 'outline' }
            return (
              <li key={item.id} className="grid gap-1 rounded-lg border p-3 text-sm">
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <div className="flex flex-wrap items-center gap-2">
                    <Badge variant={meta.variant} appearance="light">
                      {meta.label}
                    </Badge>
                    <span className="font-semibold">{item.attendee_name || 'Peserta'}</span>
                  </div>
                  <span className="text-xs text-muted-foreground">
                    {new Date(item.acted_at).toLocaleString('id-ID', {
                      timeZone: event.timezone,
                      dateStyle: 'medium',
                      timeStyle: 'medium',
                    })}
                  </span>
                </div>
                {item.reason && <p className="text-xs">Alasan: {item.reason}</p>}
                <p className="text-xs text-muted-foreground">
                  Petugas: {item.actor_email || '—'} · Gerbang: {item.gate || '—'}
                  {item.previous_status ? ` · Status sebelumnya: ${item.previous_status}` : ''}
                </p>
              </li>
            )
          })}
        </ul>
      )}

      {total > pageSize && (
        <div className="flex items-center justify-between gap-2 pt-2">
          <Button
            type="button"
            variant="outline"
            size="sm"
            disabled={!hasPrev || audit.isFetching}
            onClick={() => setOffset(Math.max(0, offset - pageSize))}
          >
            <ChevronLeft />
            Sebelumnya
          </Button>
          <span className="text-xs text-muted-foreground">
            {offset + 1}–{Math.min(offset + items.length, total)} dari {total}
          </span>
          <Button
            type="button"
            variant="outline"
            size="sm"
            disabled={!hasNext || audit.isFetching}
            onClick={() => setOffset(offset + pageSize)}
          >
            Berikutnya
            <ChevronRight />
          </Button>
        </div>
      )}
    </div>
  )
}
