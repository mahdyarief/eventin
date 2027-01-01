import { useQuery } from '@tanstack/react-query'
import { RefreshCw } from 'lucide-react'

import { LoadingState } from '@/components/block/common/loading-state'
import {
  formatConversionRate,
  formatPercent,
  shouldShowConversion,
} from '@/components/events/admin/event-metrics'
import { ReportBarChart, type ReportBarDatum } from '@/components/events/admin/ReportBarChart'
import { ReportShareBar, ReportStat } from '@/components/events/admin/ReportStats'
import { Button } from '@/components/ui/button'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import type { EventReport, ManagedEvent } from '@/lib/api/models/admin-event'
import { adminEventQueries } from '@/lib/api/queries/admin-events'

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
    <div className="grid grid-cols-1 gap-5 px-5 py-5">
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

      {!query.error && query.isPending && <LoadingState label="Memuat laporan statistik…" />}

      {report && (
        <>
          <dl className="grid grid-cols-2 gap-3 sm:grid-cols-4">
            <ReportStat
              label="Terdaftar aktif"
              value={report.registered.toLocaleString('id-ID')}
              note={`dari ${report.capacity.toLocaleString('id-ID')} kuota`}
            />
            <ReportStat
              label="Hadir"
              value={report.checked_in.toLocaleString('id-ID')}
              note={formatPercent(report.attendance_rate)}
              tone="text-success"
            />
            <ReportStat
              label="Tidak hadir"
              value={report.no_show.toLocaleString('id-ID')}
              note={formatPercent(report.no_show_rate)}
              tone="text-warning"
            />
            <ReportStat
              label="Keterisian"
              value={
                report.capacity > 0
                  ? formatPercent(Math.round((report.registered / report.capacity) * 1000) / 10)
                  : '0%'
              }
              note="dari kapasitas acara"
            />
          </dl>

          <ReportShareBar
            title="Perbandingan hadir & tidak hadir"
            note="Persentase dihitung dari peserta terdaftar yang sudah disetujui dan tidak dibatalkan."
            parts={[
              { label: 'Hadir', rate: report.attendance_rate, className: 'bg-primary' },
              { label: 'Tidak hadir', rate: report.no_show_rate, className: 'bg-warning' },
            ]}
          />

          <dl className="grid grid-cols-2 gap-3 sm:grid-cols-4">
            <ReportStat
              label="Kunjungan halaman"
              value={report.page_views.toLocaleString('id-ID')}
              note="agregat harian publik"
            />
            <ReportStat
              label="Konversi pendaftar"
              value={formatConversionRate(
                report.page_views,
                report.registered,
                report.conversion_rate,
              )}
              note={
                shouldShowConversion(report.page_views, report.registered)
                  ? 'pendaftar aktif / kunjungan'
                  : 'data kunjungan belum cukup'
              }
            />
            <ReportStat
              label="Jamaah baru"
              value={report.new_attendees.toLocaleString('id-ID')}
              note={formatPercent(report.new_attendee_rate)}
            />
            <ReportStat
              label="Jamaah kembali"
              value={report.returning_attendees.toLocaleString('id-ID')}
              note={formatPercent(report.returning_attendee_rate)}
            />
          </dl>

          <ReportShareBar
            title="Komposisi jamaah baru & kembali"
            note="Dihitung berdasarkan identitas email unik pada pendaftar aktif. Jamaah kembali adalah email yang pernah terdaftar aktif pada acara sebelumnya."
            parts={[
              { label: 'Jamaah baru', rate: report.new_attendee_rate, className: 'bg-primary' },
              {
                label: 'Jamaah kembali',
                rate: report.returning_attendee_rate,
                className: 'bg-info',
              },
            ]}
          />

          <ReportBarChart
            title="Registrasi harian"
            description={`Jumlah pendaftar aktif per tanggal (${report.timezone}).`}
            data={buildDailyData(report)}
            emptyMessage="Belum ada data registrasi harian untuk acara ini."
          />

          <ReportBarChart
            title="Kedatangan (check-in) per jam"
            description={`Jumlah peserta check-in per jam sesuai zona waktu ${report.timezone}.`}
            data={buildHourlyData(report)}
            emptyMessage="Belum ada data check-in untuk acara ini."
          />
        </>
      )}
    </div>
  )
}
