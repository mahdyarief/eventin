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
    <section className="rounded-xl border bg-card p-4 shadow-xs">
      <h3 className="text-sm font-semibold">Statistik per sesi</h3>
      <p className="mt-0.5 text-xs text-muted-foreground">
        Jumlah hadir, pendaftar aktif, dan sisa kuota tiap sesi.
      </p>
      {sessions.length === 0 ? (
        <p className="mt-3 text-sm text-muted-foreground">Belum ada data sesi atau pendaftar.</p>
      ) : (
        <div className="mt-3 overflow-x-auto">
          <table className="w-full min-w-[34rem] border-collapse text-left text-sm">
            <thead>
              <tr className="border-b text-xs text-muted-foreground">
                <th className="py-2 pr-3 font-medium">Sesi</th>
                <th className="px-2 py-2 font-medium">Gerbang</th>
                <th className="px-2 py-2 text-right font-medium">Di lokasi</th>
                <th className="px-2 py-2 text-right font-medium">Pernah hadir</th>
                <th className="px-2 py-2 text-right font-medium">Terdaftar</th>
                <th className="px-2 py-2 text-right font-medium">Daftar tunggu</th>
                <th className="px-2 py-2 text-right font-medium">Belum hadir</th>
                <th className="px-2 py-2 text-right font-medium">Dapat dipesan</th>
                <th className="py-2 pl-2 text-right font-medium">Tingkat</th>
              </tr>
            </thead>
            <tbody className="divide-y">
              {sessions.map((session) => (
                <tr key={session.session_id ?? 'unassigned'}>
                  <td className="py-2.5 pr-3 font-medium">{sessionLabel(session)}</td>
                  <td className="px-2 py-2.5 text-muted-foreground">
                    {session.gate ? session.gate : '—'}
                  </td>
                  <td className="px-2 py-2.5 text-right text-teal-700 tabular-nums dark:text-teal-400">
                    {session.checked_in.toLocaleString('id-ID')}
                  </td>
                  <td className="px-2 py-2.5 text-right tabular-nums">
                    {session.ever_checked_in.toLocaleString('id-ID')}
                  </td>
                  <td className="px-2 py-2.5 text-right tabular-nums">
                    {session.registered.toLocaleString('id-ID')}
                  </td>
                  <td className="px-2 py-2.5 text-right text-muted-foreground tabular-nums">
                    {session.waitlist_offered.toLocaleString('id-ID')}
                  </td>
                  <td className="px-2 py-2.5 text-right text-muted-foreground tabular-nums">
                    {session.not_checked_in.toLocaleString('id-ID')}
                  </td>
                  <td className="px-2 py-2.5 text-right tabular-nums">
                    {quotaLabel(session.remaining_quota, session.capacity)}
                  </td>
                  <td className="py-2.5 pl-2 text-right tabular-nums">
                    {formatPercent(session.attendance_rate)}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </section>
  )
}

function GateStatsTable({ gates }: { gates: GateMonitorStat[] }) {
  return (
    <section className="rounded-xl border bg-card p-4 shadow-xs">
      <h3 className="text-sm font-semibold">Statistik per gerbang</h3>
      <p className="mt-0.5 text-xs text-muted-foreground">
        Ringkasan scan berhasil, duplikat, dan ditolak pada tiap gerbang.
      </p>
      {gates.length === 0 ? (
        <p className="mt-3 text-sm text-muted-foreground">Belum ada aktivitas scan per gerbang.</p>
      ) : (
        <div className="mt-3 overflow-x-auto">
          <table className="w-full min-w-[34rem] border-collapse text-left text-sm">
            <thead>
              <tr className="border-b text-xs text-muted-foreground">
                <th className="py-2 pr-3 font-medium">Gerbang</th>
                <th className="px-2 py-2 text-right font-medium">Hadir</th>
                <th className="px-2 py-2 text-right font-medium">Berhasil</th>
                <th className="px-2 py-2 text-right font-medium">Duplikat</th>
                <th className="px-2 py-2 text-right font-medium">Ditolak</th>
                <th className="px-2 py-2 text-right font-medium">Check-out</th>
                <th className="py-2 pl-2 text-right font-medium">Total scan</th>
              </tr>
            </thead>
            <tbody className="divide-y">
              {gates.map((gate) => (
                <tr key={gate.gate || 'empty'}>
                  <td className="py-2.5 pr-3 font-medium">{gateLabel(gate.gate)}</td>
                  <td className="px-2 py-2.5 text-right tabular-nums">
                    {gate.checked_in.toLocaleString('id-ID')}
                  </td>
                  <td className="px-2 py-2.5 text-right text-teal-700 tabular-nums dark:text-teal-400">
                    {gate.accepted_scans.toLocaleString('id-ID')}
                  </td>
                  <td className="px-2 py-2.5 text-right text-amber-700 tabular-nums dark:text-amber-400">
                    {gate.duplicate_scans.toLocaleString('id-ID')}
                  </td>
                  <td className="px-2 py-2.5 text-right text-destructive tabular-nums">
                    {gate.rejected_scans.toLocaleString('id-ID')}
                  </td>
                  <td className="px-2 py-2.5 text-right text-muted-foreground tabular-nums">
                    {gate.checked_out_scans.toLocaleString('id-ID')}
                  </td>
                  <td className="py-2.5 pl-2 text-right font-medium tabular-nums">
                    {gate.total_scans.toLocaleString('id-ID')}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </section>
  )
}

function StaffStatsTable({ staff, timezone }: { staff: StaffMonitorStat[]; timezone: string }) {
  return (
    <section className="rounded-xl border bg-card p-4 shadow-xs">
      <h3 className="text-sm font-semibold">Statistik per petugas</h3>
      <p className="mt-0.5 text-xs text-muted-foreground">
        Performa pemeriksaan tiket per petugas (termasuk scan berhasil, duplikat, dan ditolak).
      </p>
      {staff.length === 0 ? (
        <p className="mt-3 text-sm text-muted-foreground">Belum ada petugas atau aktivitas scan.</p>
      ) : (
        <div className="mt-3 overflow-x-auto">
          <table className="w-full min-w-[40rem] border-collapse text-left text-sm">
            <thead>
              <tr className="border-b text-xs text-muted-foreground">
                <th className="py-2 pr-3 font-medium">Petugas</th>
                <th className="px-2 py-2 font-medium">Penugasan</th>
                <th className="px-2 py-2 text-right font-medium">Hadir</th>
                <th className="px-2 py-2 text-right font-medium">Berhasil</th>
                <th className="px-2 py-2 text-right font-medium">Duplikat</th>
                <th className="px-2 py-2 text-right font-medium">Ditolak</th>
                <th className="px-2 py-2 text-right font-medium">Total scan</th>
                <th className="py-2 pl-2 text-right font-medium">Scan terakhir</th>
              </tr>
            </thead>
            <tbody className="divide-y">
              {staff.map((item) => (
                <tr key={item.user_id}>
                  <td className="py-2.5 pr-3">
                    <div className="font-medium wrap-anywhere">{item.email}</div>
                    <div className="text-xs text-muted-foreground">{roleLabel(item.role)}</div>
                  </td>
                  <td className="px-2 py-2.5 text-xs text-muted-foreground">
                    {staffAssignmentLabel(item)}
                  </td>
                  <td className="px-2 py-2.5 text-right tabular-nums">
                    {item.checked_in.toLocaleString('id-ID')}
                  </td>
                  <td className="px-2 py-2.5 text-right text-teal-700 tabular-nums dark:text-teal-400">
                    {item.accepted_scans.toLocaleString('id-ID')}
                  </td>
                  <td className="px-2 py-2.5 text-right text-amber-700 tabular-nums dark:text-amber-400">
                    {item.duplicate_scans.toLocaleString('id-ID')}
                  </td>
                  <td className="px-2 py-2.5 text-right text-destructive tabular-nums">
                    {item.rejected_scans.toLocaleString('id-ID')}
                  </td>
                  <td className="px-2 py-2.5 text-right font-medium tabular-nums">
                    {item.total_scans.toLocaleString('id-ID')}
                  </td>
                  <td className="py-2.5 pl-2 text-right text-xs text-muted-foreground tabular-nums">
                    {formatTime(item.last_scan_at, timezone)}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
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
                : 'inline-flex items-center gap-1.5 rounded-full bg-teal-100 px-2.5 py-1 font-medium text-teal-900 dark:bg-teal-950/60 dark:text-teal-200'
            }
          >
            <span
              className={
                paused
                  ? 'size-1.5 rounded-full bg-muted-foreground'
                  : 'size-1.5 animate-pulse rounded-full bg-teal-600'
              }
            />
            {paused ? 'Dijeda' : `Setiap ${intervalMs / 1000} detik`}
          </span>
          {isStale && (
            <Badge
              variant="outline"
              className="border-amber-500/50 bg-amber-100 text-amber-900 dark:bg-amber-950/60 dark:text-amber-200"
            >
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
          className="flex items-center gap-2 rounded-lg border border-amber-500/50 bg-amber-50 px-4 py-3 text-sm text-amber-900 dark:bg-amber-950/40 dark:text-amber-200"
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
              <dd className="mt-1 text-2xl font-semibold text-teal-700 tabular-nums dark:text-teal-400">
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
              <dd className="mt-1 text-2xl font-semibold text-amber-700 tabular-nums dark:text-amber-400">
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
