import { useQuery } from '@tanstack/react-query'
import { AlertTriangle, Pause, Play, RefreshCw } from 'lucide-react'
import { useEffect, useState } from 'react'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import type {
  GateMonitorStat,
  ManagedEvent,
  SessionMonitorStat,
  StaffMonitorStat,
} from '@/lib/api/models/admin-event'
import { adminEventQueries } from '@/lib/api/queries/admin-events'
import {
  createMonitorPollState,
  isMonitorDataStale,
  nextMonitorPollState,
} from '@/lib/monitor-stale'

const INTERVAL_OPTIONS = [
  { label: 'Setiap 5 detik', value: '5000' },
  { label: 'Setiap 10 detik', value: '10000' },
  { label: 'Setiap 30 detik', value: '30000' },
] as const

const ROLE_LABELS: Record<string, string> = {
  manager: 'Pengelola',
  staff: 'Petugas',
}

function formatPercent(value: number) {
  return `${value.toLocaleString('id-ID', { minimumFractionDigits: 0, maximumFractionDigits: 1 })}%`
}

function formatTime(iso: string | null, timezone: string) {
  if (!iso) return '—'
  return new Date(iso).toLocaleTimeString('id-ID', {
    timeZone: timezone,
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
  })
}

function roleLabel(role: string) {
  return ROLE_LABELS[role] ?? 'Admin'
}

function gateLabel(gate: string) {
  return gate.trim() || 'Tanpa gerbang'
}

function sessionLabel(session: SessionMonitorStat) {
  if (!session.session_id) return 'Tanpa sesi / Umum'
  return session.title || 'Sesi tanpa nama'
}

function quotaLabel(remaining: number | null, capacity: number | null) {
  if (capacity === null || remaining === null) return '—'
  return `${remaining.toLocaleString('id-ID')} / ${capacity.toLocaleString('id-ID')}`
}

function staffAssignmentLabel(staff: StaffMonitorStat) {
  const parts: string[] = []
  if (staff.assigned_gate) parts.push(staff.assigned_gate)
  if (staff.assigned_session_title) parts.push(staff.assigned_session_title)
  if (parts.length === 0) return 'Semua gerbang/sesi'
  return parts.join(' · ')
}

function SessionStatsTable({ sessions }: { sessions: SessionMonitorStat[] }) {
  return (
    <section>
      <h3 className="text-sm font-semibold">Statistik per sesi</h3>
      <p className="mt-0.5 text-xs text-muted-foreground">
        Jumlah hadir, pendaftar aktif, dan sisa kuota tiap sesi.
      </p>
      {sessions.length === 0 ? (
        <p className="mt-3 text-sm text-muted-foreground">Belum ada data sesi atau pendaftar.</p>
      ) : (
        <Table containerClassName="mt-3" className="min-w-[34rem]">
          <TableHeader>
            <TableRow>
              <TableHead>Sesi</TableHead>
              <TableHead>Gerbang</TableHead>
              <TableHead className="text-right">Di lokasi</TableHead>
              <TableHead className="text-right">Pernah hadir</TableHead>
              <TableHead className="text-right">Terdaftar</TableHead>
              <TableHead className="text-right">Daftar tunggu</TableHead>
              <TableHead className="text-right">Belum hadir</TableHead>
              <TableHead className="text-right">Dapat dipesan</TableHead>
              <TableHead className="text-right">Tingkat</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {sessions.map((session) => (
              <TableRow key={session.session_id ?? 'unassigned'}>
                <TableCell className="min-w-48 font-medium">{sessionLabel(session)}</TableCell>
                <TableCell className="text-muted-foreground">
                  {session.gate ? session.gate : '—'}
                </TableCell>
                <TableCell className="text-right text-success tabular-nums">
                  {session.checked_in.toLocaleString('id-ID')}
                </TableCell>
                <TableCell className="text-right tabular-nums">
                  {session.ever_checked_in.toLocaleString('id-ID')}
                </TableCell>
                <TableCell className="text-right tabular-nums">
                  {session.registered.toLocaleString('id-ID')}
                </TableCell>
                <TableCell className="text-right text-muted-foreground tabular-nums">
                  {session.waitlist_offered.toLocaleString('id-ID')}
                </TableCell>
                <TableCell className="text-right text-muted-foreground tabular-nums">
                  {session.not_checked_in.toLocaleString('id-ID')}
                </TableCell>
                <TableCell className="text-right tabular-nums">
                  {quotaLabel(session.remaining_quota, session.capacity)}
                </TableCell>
                <TableCell className="text-right tabular-nums">
                  {formatPercent(session.attendance_rate)}
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      )}
    </section>
  )
}

function GateStatsTable({ gates }: { gates: GateMonitorStat[] }) {
  return (
    <section>
      <h3 className="text-sm font-semibold">Statistik per gerbang</h3>
      <p className="mt-0.5 text-xs text-muted-foreground">
        Ringkasan scan berhasil, duplikat, dan ditolak pada tiap gerbang.
      </p>
      {gates.length === 0 ? (
        <p className="mt-3 text-sm text-muted-foreground">Belum ada aktivitas scan per gerbang.</p>
      ) : (
        <Table containerClassName="mt-3" className="min-w-[34rem]">
          <TableHeader>
            <TableRow>
              <TableHead>Gerbang</TableHead>
              <TableHead className="text-right">Hadir</TableHead>
              <TableHead className="text-right">Berhasil</TableHead>
              <TableHead className="text-right">Duplikat</TableHead>
              <TableHead className="text-right">Ditolak</TableHead>
              <TableHead className="text-right">Check-out</TableHead>
              <TableHead className="text-right">Total scan</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {gates.map((gate) => (
              <TableRow key={gate.gate || 'empty'}>
                <TableCell className="font-medium">{gateLabel(gate.gate)}</TableCell>
                <TableCell className="text-right tabular-nums">
                  {gate.checked_in.toLocaleString('id-ID')}
                </TableCell>
                <TableCell className="text-right text-success tabular-nums">
                  {gate.accepted_scans.toLocaleString('id-ID')}
                </TableCell>
                <TableCell className="text-right text-warning tabular-nums">
                  {gate.duplicate_scans.toLocaleString('id-ID')}
                </TableCell>
                <TableCell className="text-right text-destructive tabular-nums">
                  {gate.rejected_scans.toLocaleString('id-ID')}
                </TableCell>
                <TableCell className="text-right text-muted-foreground tabular-nums">
                  {gate.checked_out_scans.toLocaleString('id-ID')}
                </TableCell>
                <TableCell className="text-right font-medium tabular-nums">
                  {gate.total_scans.toLocaleString('id-ID')}
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      )}
    </section>
  )
}

function StaffStatsTable({ staff, timezone }: { staff: StaffMonitorStat[]; timezone: string }) {
  return (
    <section>
      <h3 className="text-sm font-semibold">Statistik per petugas</h3>
      <p className="mt-0.5 text-xs text-muted-foreground">
        Performa pemeriksaan tiket per petugas (termasuk scan berhasil, duplikat, dan ditolak).
      </p>
      {staff.length === 0 ? (
        <p className="mt-3 text-sm text-muted-foreground">Belum ada petugas atau aktivitas scan.</p>
      ) : (
        <Table containerClassName="mt-3" className="min-w-[40rem]">
          <TableHeader>
            <TableRow>
              <TableHead>Petugas</TableHead>
              <TableHead>Penugasan</TableHead>
              <TableHead className="text-right">Hadir</TableHead>
              <TableHead className="text-right">Berhasil</TableHead>
              <TableHead className="text-right">Duplikat</TableHead>
              <TableHead className="text-right">Ditolak</TableHead>
              <TableHead className="text-right">Total scan</TableHead>
              <TableHead className="text-right">Scan terakhir</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {staff.map((item) => (
              <TableRow key={item.user_id}>
                <TableCell>
                  <div className="font-medium wrap-anywhere">{item.email}</div>
                  <div className="text-xs text-muted-foreground">{roleLabel(item.role)}</div>
                </TableCell>
                <TableCell className="text-xs text-muted-foreground">
                  {staffAssignmentLabel(item)}
                </TableCell>
                <TableCell className="text-right tabular-nums">
                  {item.checked_in.toLocaleString('id-ID')}
                </TableCell>
                <TableCell className="text-right text-success tabular-nums">
                  {item.accepted_scans.toLocaleString('id-ID')}
                </TableCell>
                <TableCell className="text-right text-warning tabular-nums">
                  {item.duplicate_scans.toLocaleString('id-ID')}
                </TableCell>
                <TableCell className="text-right text-destructive tabular-nums">
                  {item.rejected_scans.toLocaleString('id-ID')}
                </TableCell>
                <TableCell className="text-right font-medium tabular-nums">
                  {item.total_scans.toLocaleString('id-ID')}
                </TableCell>
                <TableCell className="text-right text-xs text-muted-foreground tabular-nums">
                  {formatTime(item.last_scan_at, timezone)}
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
      )}
    </section>
  )
}

export function AttendanceMonitorPanel({ event }: { event: ManagedEvent }) {
  const [paused, setPaused] = useState(false)
  const [intervalMs, setIntervalMs] = useState<number>(10_000)
  const query = useQuery(adminEventQueries.monitor(event.id, paused ? false : intervalMs))
  const [pollState, setPollState] = useState(() => createMonitorPollState(event.id))

  useEffect(() => {
    setPollState((prev) =>
      nextMonitorPollState(prev, event.id, query.dataUpdatedAt, query.errorUpdatedAt),
    )
  }, [event.id, query.dataUpdatedAt, query.errorUpdatedAt])

  const isStale = isMonitorDataStale(pollState)
  const monitor = query.data
  const lastUpdated = monitor?.generated_at
    ? new Date(monitor.generated_at).toLocaleString('id-ID', {
        timeZone: monitor.timezone,
        dateStyle: 'medium',
        timeStyle: 'medium',
      })
    : null

  return (
    <div className="grid gap-5 px-5 py-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
          <span
            className={
              paused
                ? 'inline-flex items-center gap-1.5 rounded-full bg-muted px-2.5 py-1 font-medium text-foreground'
                : 'inline-flex items-center gap-1.5 rounded-full bg-success-soft px-2.5 py-1 font-medium text-success'
            }
          >
            <span
              className={
                paused
                  ? 'size-1.5 rounded-full bg-muted-foreground'
                  : 'size-1.5 animate-pulse rounded-full bg-primary'
              }
            />
            {paused ? 'Dijeda' : `Setiap ${intervalMs / 1000} detik`}
          </span>
          {isStale && (
            <Badge variant="warning" appearance="outline">
              <AlertTriangle className="size-3" />
              Data kedaluwarsa
            </Badge>
          )}
          {lastUpdated && <span>Diperbarui {lastUpdated}</span>}
        </div>
        <div className="flex flex-wrap items-center gap-2">
          <Select
            value={String(intervalMs)}
            onValueChange={(value) => {
              setIntervalMs(Number(value))
              setPaused(false)
            }}
          >
            <SelectTrigger size="sm" className="w-[148px]" aria-label="Interval pembaruan otomatis">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              {INTERVAL_OPTIONS.map((option) => (
                <SelectItem key={option.value} value={option.value}>
                  {option.label}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
          <Button variant="outline" size="sm" onClick={() => setPaused((prev) => !prev)}>
            {paused ? <Play /> : <Pause />}
            {paused ? 'Lanjutkan' : 'Jeda'}
          </Button>
          <Button
            variant="outline"
            size="sm"
            disabled={query.isFetching}
            onClick={() => void query.refetch()}
          >
            <RefreshCw className={query.isFetching ? 'animate-spin' : ''} />
            Segarkan
          </Button>
        </div>
      </div>

      {isStale && (
        <p
          role="status"
          className="flex items-center gap-2 rounded-lg border border-warning/30 bg-warning-soft px-4 py-3 text-sm text-warning"
        >
          <AlertTriangle className="size-4 shrink-0" />
          <span>
            Data kedaluwarsa — gagal memperbarui selama {pollState.consecutiveFailures} interval
            berturut-turut.
          </span>
        </p>
      )}

      {query.error && (
        <p
          role="alert"
          className="rounded-lg border border-destructive p-4 text-sm text-destructive"
        >
          {axiosErrorMessage(query.error)}
        </p>
      )}

      {!query.error && query.isPending && (
        <p role="status" className="text-sm text-muted-foreground">
          Memuat monitor kehadiran…
        </p>
      )}

      {monitor && (
        <>
          <dl className="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-6">
            <div className="rounded-xl border bg-card p-3.5 shadow-xs">
              <dt className="text-xs text-muted-foreground">Sedang di lokasi</dt>
              <dd className="mt-1 text-2xl font-semibold text-success tabular-nums">
                {monitor.checked_in.toLocaleString('id-ID')}
              </dd>
              <p className="mt-0.5 text-xs text-muted-foreground tabular-nums">
                check-out: {monitor.checked_out.toLocaleString('id-ID')}
              </p>
            </div>
            <div className="rounded-xl border bg-card p-3.5 shadow-xs">
              <dt className="text-xs text-muted-foreground">Pernah hadir</dt>
              <dd className="mt-1 text-2xl font-semibold tabular-nums">
                {monitor.ever_checked_in.toLocaleString('id-ID')}
              </dd>
              <p className="mt-0.5 text-xs text-muted-foreground tabular-nums">
                {formatPercent(monitor.attendance_rate)} dari{' '}
                {monitor.registered.toLocaleString('id-ID')} terdaftar
              </p>
            </div>
            <div className="rounded-xl border bg-card p-3.5 shadow-xs">
              <dt className="text-xs text-muted-foreground">Belum hadir</dt>
              <dd className="mt-1 text-2xl font-semibold text-warning tabular-nums">
                {monitor.not_checked_in.toLocaleString('id-ID')}
              </dd>
              <p className="mt-0.5 text-xs text-muted-foreground">peserta aktif belum scan</p>
            </div>
            <div className="rounded-xl border bg-card p-3.5 shadow-xs">
              <dt className="text-xs text-muted-foreground">Terdaftar</dt>
              <dd className="mt-1 text-2xl font-semibold tabular-nums">
                {monitor.registered.toLocaleString('id-ID')}
              </dd>
              <p className="mt-0.5 text-xs text-muted-foreground tabular-nums">
                kapasitas {monitor.capacity.toLocaleString('id-ID')}
              </p>
            </div>
            <div className="rounded-xl border bg-card p-3.5 shadow-xs">
              <dt className="text-xs text-muted-foreground">Dicadangkan daftar tunggu</dt>
              <dd className="mt-1 text-2xl font-semibold tabular-nums">
                {monitor.waitlist_offered.toLocaleString('id-ID')}
              </dd>
              <p className="mt-0.5 text-xs text-muted-foreground">
                tawaran aktif belum kedaluwarsa
              </p>
            </div>
            <div className="rounded-xl border bg-card p-3.5 shadow-xs">
              <dt className="text-xs text-muted-foreground">Dapat dipesan</dt>
              <dd className="mt-1 text-2xl font-semibold tabular-nums">
                {monitor.bookable.toLocaleString('id-ID')}
              </dd>
              <p className="mt-0.5 text-xs text-muted-foreground tabular-nums">
                tersisa dari {monitor.capacity.toLocaleString('id-ID')} kursi
              </p>
            </div>
          </dl>

          <p className="text-xs text-muted-foreground">
            Angka kehadiran dihitung dari peserta aktif (disetujui & tidak dibatalkan) sehingga
            selaras dengan laporan dan ekspor CSV/XLSX pada waktu yang sama.
          </p>

          <SessionStatsTable sessions={monitor.sessions} />
          <GateStatsTable gates={monitor.gates} />
          <StaffStatsTable staff={monitor.staff} timezone={monitor.timezone} />
        </>
      )}
    </div>
  )
}
