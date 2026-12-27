import { useQuery } from '@tanstack/react-query'
import { RefreshCw } from 'lucide-react'

import { formatConversionRate, shouldShowConversion } from '@/components/events/admin/event-metrics'
import { ReportBarChart, type ReportBarDatum } from '@/components/events/admin/ReportBarChart'
import { Button } from '@/components/ui/button'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import type { EventReport, ManagedEvent } from '@/lib/api/models/admin-event'
import { adminEventQueries } from '@/lib/api/queries/admin-events'

function formatPercent(value: number) {
  return `${value.toLocaleString('id-ID', { minimumFractionDigits: 0, maximumFractionDigits: 1 })}%`
}

function formatDayLabel(isoDate: string) {
  const parts = isoDate.split('-')
  if (parts.length !== 3) return isoDate
  const date = new Date(Date.UTC(Number(parts[0]), Number(parts[1]) - 1, Number(parts[2])))
  if (Number.isNaN(date.getTime())) return isoDate
  return date.toLocaleDateString('id-ID', { day: '2-digit', month: 'short', timeZone: 'UTC' })
}

function formatFullDay(isoDate: string) {
  const parts = isoDate.split('-')
  if (parts.length !== 3) return isoDate
  const date = new Date(Date.UTC(Number(parts[0]), Number(parts[1]) - 1, Number(parts[2])))
  if (Number.isNaN(date.getTime())) return isoDate
  return date.toLocaleDateString('id-ID', {
    day: 'numeric',
    month: 'long',
    year: 'numeric',
    timeZone: 'UTC',
  })
}

function buildDailyData(report: EventReport): ReportBarDatum[] {
  return report.daily_registrations.map((point) => ({
    key: point.date,
    label: formatDayLabel(point.date),
    fullLabel: formatFullDay(point.date),
    value: point.count,
  }))
}

function buildHourlyData(report: EventReport): ReportBarDatum[] {
  const multiDay = new Set(report.hourly_check_ins.map((point) => point.date)).size > 1
  return report.hourly_check_ins.map((point) => ({
    key: point.hour,
    label: multiDay ? `${formatDayLabel(point.date)} ${point.label}` : point.label,
    fullLabel: `${formatFullDay(point.date)} pukul ${point.label} (${report.timezone})`,
    value: point.count,
  }))
}

export function EventReportsPanel({ event }: { event: ManagedEvent }) {
  const query = useQuery(adminEventQueries.reports(event.id))
  const report = query.data
  const generatedAt = report?.generated_at
    ? new Date(report.generated_at).toLocaleString('id-ID', {
        timeZone: report.timezone,
        dateStyle: 'medium',
        timeStyle: 'short',
      })
    : null

  return (
    <div className="grid gap-5 px-5 py-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="text-xs text-muted-foreground">
          Zona waktu laporan: <span className="font-medium text-foreground">{event.timezone}</span>
          {generatedAt && ` · Diperbarui ${generatedAt}`}
        </div>
        <Button
          variant="outline"
          size="sm"
          disabled={query.isFetching}
          onClick={() => void query.refetch()}
        >
          <RefreshCw className={query.isFetching ? 'animate-spin' : ''} />
          Muat ulang
        </Button>
      </div>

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
          Memuat laporan statistik…
        </p>
      )}

      {report && (
        <>
          <dl className="grid grid-cols-2 gap-3 sm:grid-cols-4">
            <div className="rounded-xl border bg-card p-3.5 shadow-xs">
              <dt className="text-xs text-muted-foreground">Terdaftar aktif</dt>
              <dd className="mt-1 text-2xl font-semibold tabular-nums">
                {report.registered.toLocaleString('id-ID')}
              </dd>
              <p className="mt-0.5 text-xs text-muted-foreground">
                dari {report.capacity.toLocaleString('id-ID')} kuota
              </p>
            </div>
            <div className="rounded-xl border bg-card p-3.5 shadow-xs">
              <dt className="text-xs text-muted-foreground">Hadir</dt>
              <dd className="mt-1 text-2xl font-semibold text-teal-700 tabular-nums dark:text-teal-400">
                {report.checked_in.toLocaleString('id-ID')}
              </dd>
              <p className="mt-0.5 text-xs text-muted-foreground tabular-nums">
                {formatPercent(report.attendance_rate)}
              </p>
            </div>
            <div className="rounded-xl border bg-card p-3.5 shadow-xs">
              <dt className="text-xs text-muted-foreground">Tidak hadir</dt>
              <dd className="mt-1 text-2xl font-semibold text-amber-700 tabular-nums dark:text-amber-400">
                {report.no_show.toLocaleString('id-ID')}
              </dd>
              <p className="mt-0.5 text-xs text-muted-foreground tabular-nums">
                {formatPercent(report.no_show_rate)}
              </p>
            </div>
            <div className="rounded-xl border bg-card p-3.5 shadow-xs">
              <dt className="text-xs text-muted-foreground">Keterisian</dt>
              <dd className="mt-1 text-2xl font-semibold tabular-nums">
                {report.capacity > 0
                  ? formatPercent(Math.round((report.registered / report.capacity) * 1000) / 10)
                  : '0%'}
              </dd>
              <p className="mt-0.5 text-xs text-muted-foreground">dari kapasitas acara</p>
            </div>
          </dl>

          <section className="rounded-xl border bg-card p-4 shadow-xs">
            <div className="mb-2 flex flex-wrap items-center justify-between gap-2 text-xs">
              <span className="font-medium">Perbandingan hadir & tidak hadir</span>
              <span className="text-muted-foreground tabular-nums">
                Hadir {formatPercent(report.attendance_rate)} · Tidak hadir{' '}
                {formatPercent(report.no_show_rate)}
              </span>
            </div>
            <div className="flex h-3 overflow-hidden rounded-full bg-muted">
              <div
                className="h-full bg-teal-600 transition-all"
                style={{ width: `${report.attendance_rate}%` }}
                aria-label={`Hadir ${formatPercent(report.attendance_rate)}`}
              />
              <div
                className="h-full bg-amber-500 transition-all"
                style={{ width: `${report.no_show_rate}%` }}
                aria-label={`Tidak hadir ${formatPercent(report.no_show_rate)}`}
              />
            </div>
            <p className="mt-2 text-xs text-muted-foreground">
              Persentase dihitung dari peserta terdaftar yang sudah disetujui dan tidak dibatalkan.
            </p>
          </section>

          <dl className="grid grid-cols-2 gap-3 sm:grid-cols-4">
            <div className="rounded-xl border bg-card p-3.5 shadow-xs">
              <dt className="text-xs text-muted-foreground">Kunjungan halaman</dt>
              <dd className="mt-1 text-2xl font-semibold tabular-nums">
                {report.page_views.toLocaleString('id-ID')}
              </dd>
              <p className="mt-0.5 text-xs text-muted-foreground">agregat harian publik</p>
            </div>
            <div className="rounded-xl border bg-card p-3.5 shadow-xs">
              <dt className="text-xs text-muted-foreground">Konversi pendaftar</dt>
              <dd className="mt-1 text-2xl font-semibold text-sky-700 tabular-nums dark:text-sky-400">
                {formatConversionRate(report.page_views, report.registered, report.conversion_rate)}
              </dd>
              <p className="mt-0.5 text-xs text-muted-foreground">
                {shouldShowConversion(report.page_views, report.registered)
                  ? 'pendaftar aktif / kunjungan'
                  : 'data kunjungan belum cukup'}
              </p>
            </div>
            <div className="rounded-xl border bg-card p-3.5 shadow-xs">
              <dt className="text-xs text-muted-foreground">Jamaah baru</dt>
              <dd className="mt-1 text-2xl font-semibold text-emerald-700 tabular-nums dark:text-emerald-400">
                {report.new_attendees.toLocaleString('id-ID')}
              </dd>
              <p className="mt-0.5 text-xs text-muted-foreground tabular-nums">
                {formatPercent(report.new_attendee_rate)}
              </p>
            </div>
            <div className="rounded-xl border bg-card p-3.5 shadow-xs">
              <dt className="text-xs text-muted-foreground">Jamaah kembali</dt>
              <dd className="mt-1 text-2xl font-semibold text-indigo-700 tabular-nums dark:text-indigo-400">
                {report.returning_attendees.toLocaleString('id-ID')}
              </dd>
              <p className="mt-0.5 text-xs text-muted-foreground tabular-nums">
                {formatPercent(report.returning_attendee_rate)}
              </p>
            </div>
          </dl>

          <section className="rounded-xl border bg-card p-4 shadow-xs">
            <div className="mb-2 flex flex-wrap items-center justify-between gap-2 text-xs">
              <span className="font-medium">Komposisi jamaah baru & kembali</span>
              <span className="text-muted-foreground tabular-nums">
                Baru {formatPercent(report.new_attendee_rate)} · Kembali{' '}
                {formatPercent(report.returning_attendee_rate)}
              </span>
            </div>
            <div className="flex h-3 overflow-hidden rounded-full bg-muted">
              <div
                className="h-full bg-emerald-600 transition-all"
                style={{ width: `${report.new_attendee_rate}%` }}
                aria-label={`Jamaah baru ${formatPercent(report.new_attendee_rate)}`}
              />
              <div
                className="h-full bg-indigo-600 transition-all"
                style={{ width: `${report.returning_attendee_rate}%` }}
                aria-label={`Jamaah kembali ${formatPercent(report.returning_attendee_rate)}`}
              />
            </div>
            <p className="mt-2 text-xs text-muted-foreground">
              Dihitung berdasarkan identitas email unik pada pendaftar aktif. Jamaah kembali adalah
              email yang pernah terdaftar aktif pada acara sebelumnya.
            </p>
          </section>

          <ReportBarChart
            title="Registrasi harian"
            description={`Jumlah pendaftar aktif per tanggal (${report.timezone}).`}
            data={buildDailyData(report)}
            emptyMessage="Belum ada data registrasi harian untuk acara ini."
            barClassName="fill-teal-600 dark:fill-teal-500"
          />

          <ReportBarChart
            title="Kedatangan (check-in) per jam"
            description={`Jumlah peserta check-in per jam sesuai zona waktu ${report.timezone}.`}
            data={buildHourlyData(report)}
            emptyMessage="Belum ada data check-in untuk acara ini."
            barClassName="fill-sky-600 dark:fill-sky-500"
          />
        </>
      )}
    </div>
  )
}
