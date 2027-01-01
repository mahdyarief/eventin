import { useQuery } from '@tanstack/react-query'
import { ChevronLeft, ChevronRight, RefreshCw } from 'lucide-react'
import { useState } from 'react'

import EmptyState from '@/components/block/common/empty-state'
import { LoadingState } from '@/components/block/common/loading-state'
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
import { useDebounce } from '@/hooks/use-debounce'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import type { ManagedEvent, ScanLogMethod, ScanLogStatus } from '@/lib/api/models/admin-event'
import { adminEventQueries } from '@/lib/api/queries/admin-events'

const pageSize = 20
const ALL_VALUE = '__all__'

const statusMeta: Record<
  ScanLogStatus,
  { label: string; variant: 'success' | 'warning' | 'destructive' | 'outline' }
> = {
  accepted: { label: 'Berhasil', variant: 'success' },
  already_checked_in: { label: 'Duplikat', variant: 'warning' },
  denied: { label: 'Ditolak', variant: 'destructive' },
  wrong_session: { label: 'Salah sesi', variant: 'destructive' },
  wrong_event: { label: 'Salah acara', variant: 'destructive' },
  revoked: { label: 'Dicabut', variant: 'destructive' },
  checked_out: { label: 'Check-out', variant: 'outline' },
  reentered: { label: 'Masuk kembali', variant: 'success' },
  reentry_denied: { label: 'Re-entry ditolak', variant: 'warning' },
}

const methodLabel: Record<ScanLogMethod, string> = {
  qr: 'QR',
  code: 'Kode',
  search: 'Pencarian',
}

export default function ScanLogsPanel({ event }: { event: ManagedEvent }) {
  const isManager = event.role === 'manager'
  const [status, setStatus] = useState<ScanLogStatus | ''>('')
  const [gateInput, setGateInput] = useState('')
  const [sessionId, setSessionId] = useState('')
  const [staffId, setStaffId] = useState('')
  const [offset, setOffset] = useState(0)

  const gate = useDebounce({ value: gateInput, delay: 300 }).trim()
  const sessions = useQuery(adminEventQueries.sessions(event.id))
  const staff = useQuery({
    ...adminEventQueries.staff(event.id),
    enabled: isManager,
  })

  const logs = useQuery(
    adminEventQueries.scanLogs(event.id, {
      status: status || undefined,
      gate: gate || undefined,
      session_id: sessionId || undefined,
      staff_id: isManager && staffId ? staffId : undefined,
      limit: pageSize,
      offset,
    }),
  )

  const data = logs.data
  const items = data?.items ?? []
  const total = data?.total ?? 0
  const hasPrev = offset > 0
  const hasNext = offset + pageSize < total

  function resetPage() {
    setOffset(0)
  }

  return (
    <div className="grid gap-4">
      <div className="grid gap-3 rounded-lg border bg-muted/30 p-3 sm:grid-cols-2">
        <label className="grid gap-1 text-sm font-medium">
          Status
          <Select
            value={status || ALL_VALUE}
            onValueChange={(value) => {
              setStatus(value === ALL_VALUE ? '' : (value as ScanLogStatus))
              resetPage()
            }}
          >
            <SelectTrigger className="font-normal">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value={ALL_VALUE}>Semua status</SelectItem>
              {(Object.keys(statusMeta) as ScanLogStatus[]).map((key) => (
                <SelectItem key={key} value={key}>
                  {statusMeta[key].label}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </label>
        <label className="grid gap-1 text-sm font-medium">
          Gerbang
          <Input
            value={gateInput}
            onChange={(e) => {
              setGateInput(e.target.value)
              resetPage()
            }}
            placeholder="Filter nama gerbang"
            className="h-9"
          />
        </label>
        {(sessions.data?.length ?? 0) > 0 && (
          <label className="grid gap-1 text-sm font-medium">
            Sesi
            <Select
              value={sessionId || ALL_VALUE}
              onValueChange={(value) => {
                setSessionId(value === ALL_VALUE ? '' : value)
                resetPage()
              }}
            >
              <SelectTrigger className="font-normal">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value={ALL_VALUE}>Semua sesi</SelectItem>
                {sessions.data?.map((s) => (
                  <SelectItem key={s.id} value={s.id}>
                    {s.title}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </label>
        )}
        {isManager && (staff.data?.length ?? 0) > 0 && (
          <label className="grid gap-1 text-sm font-medium">
            Petugas
            <Select
              value={staffId || ALL_VALUE}
              onValueChange={(value) => {
                setStaffId(value === ALL_VALUE ? '' : value)
                resetPage()
              }}
            >
              <SelectTrigger className="font-normal">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value={ALL_VALUE}>Semua petugas</SelectItem>
                {staff.data?.map((s) => (
                  <SelectItem key={s.user_id} value={s.user_id}>
                    {s.email}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </label>
        )}
      </div>

      <div className="flex items-center justify-between gap-2 text-sm text-muted-foreground">
        <span>Total catatan: {total}</span>
        <Button
          type="button"
          variant="outline"
          size="sm"
          disabled={logs.isFetching}
          onClick={() => logs.refetch()}
        >
          <RefreshCw className={logs.isFetching ? 'animate-spin' : ''} />
          Muat ulang
        </Button>
      </div>

      {logs.isPending && <LoadingState label="Memuat riwayat scan…" />}
      {logs.error && (
        <p role="alert" className="text-sm text-destructive">
          {axiosErrorMessage(logs.error)}
        </p>
      )}
      {!logs.isPending && !logs.error && items.length === 0 && (
        <EmptyState framed title="Belum ada riwayat scan yang cocok" />
      )}

      {items.length > 0 && (
        <ul className="grid gap-2">
          {items.map((item) => {
            const meta = statusMeta[item.status] ?? { label: item.status, variant: 'outline' }
            return (
              <li key={item.id} className="grid gap-1 rounded-lg border p-3 text-sm">
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <div className="flex flex-wrap items-center gap-2">
                    <Badge variant={meta.variant} appearance="light">
                      {meta.label}
                    </Badge>
                    <span className="font-semibold">
                      {item.attendee_name || 'Tiket tidak dikenal'}
                    </span>
                  </div>
                  <span className="text-xs text-muted-foreground">
                    {new Date(item.scanned_at).toLocaleString('id-ID', {
                      timeZone: event.timezone,
                      dateStyle: 'medium',
                      timeStyle: 'medium',
                    })}
                  </span>
                </div>
                {item.message && <p className="text-xs text-muted-foreground">{item.message}</p>}
                <p className="text-xs text-muted-foreground">
                  Gerbang: {item.gate || '—'}
                  {item.session_title ? ` · Sesi: ${item.session_title}` : ''}
                  {' · '}
                  Metode: {methodLabel[item.method] ?? item.method}
                  {' · '}
                  Petugas: {item.scanned_by_email || '—'}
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
            disabled={!hasPrev || logs.isFetching}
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
            disabled={!hasNext || logs.isFetching}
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
