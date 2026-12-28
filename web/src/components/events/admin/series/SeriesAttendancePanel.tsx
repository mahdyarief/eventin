import { IconAlertTriangle, IconAward, IconDownload } from '@tabler/icons-react'
import { useMutation, useQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { toast } from 'sonner'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import type { EventSeries, SeriesAttendanceRow } from '@/lib/api/models/series'
import { seriesQueries } from '@/lib/api/queries/series'

import { openOrDownloadPdf } from '../download-blob'
import { isStartedNotCompleted, safeFilePart } from './series-display'

interface SeriesAttendancePanelProps {
  series: EventSeries
}

function attendanceRowKey(row: SeriesAttendanceRow) {
  const email = row.email.trim().toLowerCase()
  const name = row.name.trim().replace(/\s+/g, ' ').toLowerCase()
  return `${email}::${name}`
}

export function SeriesAttendancePanel({ series }: SeriesAttendancePanelProps) {
  const attendanceQuery = useQuery(seriesQueries.attendance(series.id))
  const issueMut = useMutation(seriesQueries.issueCertificates())
  const [downloadingId, setDownloadingId] = useState<string | null>(null)

  const summary = attendanceQuery.data
  const rows = summary?.rows ?? []
  const unfinishedCount = (series.events ?? []).filter(
    (item) =>
      item.status !== 'draft' &&
      item.status !== 'cancelled' &&
      !item.completed_at &&
      item.status !== 'archived',
  ).length
  const startedUnfinishedCount = (series.events ?? []).filter((item) =>
    isStartedNotCompleted(item),
  ).length

  const handleIssue = () => {
    issueMut.mutate(series.id, {
      onSuccess: (result) => {
        toast.success(
          `Sertifikat diproses: ${result.issued_count} baru, ${result.skipped_count} sudah terbit (dipertahankan).`,
        )
      },
      onError: (err) => toast.error(axiosErrorMessage(err)),
    })
  }

  const handleDownloadPdf = async (row: SeriesAttendanceRow) => {
    const certId = row.certificate_id
    if (!certId) return
    setDownloadingId(certId)
    try {
      const blob = await seriesQueries.certificatePdf(series.id, certId)
      const filename = `sertifikat-${safeFilePart(series.slug, 'seri')}-${safeFilePart(row.name, 'peserta')}.pdf`
      openOrDownloadPdf(blob, filename)
    } catch (err) {
      toast.error(axiosErrorMessage(err))
    } finally {
      setDownloadingId((current) => (current === certId ? null : current))
    }
  }

  return (
    <Card>
      <CardHeader className="flex flex-col items-start justify-between gap-3 px-5 py-4 sm:flex-row sm:items-center">
        <div className="min-w-0 flex-1 space-y-1">
          <CardTitle className="text-base">Rekap kehadiran & sertifikat</CardTitle>
          <CardDescription>
            Dihitung lintas pertemuan (published/closed/archived) berdasarkan email dan nama
            ternormalisasi. Ambang kelulusan:{' '}
            <strong className="tabular-nums">{series.certificate_threshold_percent}%</strong>
            {summary && summary.total_sessions > 0 ? (
              <>
                {' '}
                (min.{' '}
                <strong className="tabular-nums">
                  {summary.required_sessions} dari {summary.total_sessions}
                </strong>{' '}
                pertemuan)
              </>
            ) : null}
            .
          </CardDescription>
        </div>
        <Button
          size="sm"
          className="shrink-0"
          onClick={handleIssue}
          disabled={
            issueMut.isPending ||
            !series.certificate_enabled ||
            !summary ||
            summary.eligible_count === 0
          }
        >
          <IconAward className="mr-1.5 size-4" />
          {issueMut.isPending ? 'Menerbitkan...' : 'Terbitkan sertifikat'}
        </Button>
      </CardHeader>
      <CardContent className="space-y-4 p-5">
        {unfinishedCount > 0 ? (
          <div className="flex items-start gap-2 rounded-lg border border-amber-300/70 bg-amber-50/70 px-3 py-2 text-xs text-amber-900 dark:border-amber-800 dark:bg-amber-950/30 dark:text-amber-200">
            <IconAlertTriangle className="mt-0.5 size-4 shrink-0" />
            <p>
              Jadwal belum final: masih ada{' '}
              <strong className="tabular-nums">{unfinishedCount}</strong> pertemuan yang belum
              ditandai selesai
              {startedUnfinishedCount > 0 ? ` (${startedUnfinishedCount} sudah mulai)` : ''}.
              Sertifikat yang sudah terbit tetap menggunakan snapshot saat penerbitan.
            </p>
          </div>
        ) : null}

        {summary ? (
          <div className="grid gap-3 sm:grid-cols-3">
            <div className="rounded-lg border border-border bg-muted/20 p-3.5">
              <p className="text-xs font-medium text-muted-foreground">Pertemuan dinilai</p>
              <p className="mt-1 text-xl font-semibold tracking-tight tabular-nums">
                {summary.total_sessions}
              </p>
              {summary.total_sessions > 0 ? (
                <p className="mt-0.5 text-xs text-muted-foreground tabular-nums">
                  Syarat lulus: {summary.required_sessions} dari {summary.total_sessions}
                </p>
              ) : null}
            </div>
            <div className="rounded-lg border border-border bg-muted/20 p-3.5">
              <p className="text-xs font-medium text-muted-foreground">Memenuhi syarat</p>
              <p className="mt-1 text-xl font-semibold tracking-tight text-teal-700 tabular-nums">
                {summary.eligible_count}
              </p>
            </div>
            <div className="rounded-lg border border-border bg-muted/20 p-3.5">
              <p className="text-xs font-medium text-muted-foreground">Sertifikat terbit</p>
              <p className="mt-1 text-xl font-semibold tracking-tight tabular-nums">
                {summary.issued_count}
              </p>
            </div>
          </div>
        ) : null}

        {attendanceQuery.isLoading ? (
          <p className="py-6 text-center text-sm text-muted-foreground">Memuat rekap...</p>
        ) : null}

        {!attendanceQuery.isLoading && rows.length === 0 ? (
          <p className="rounded-lg border border-dashed px-4 py-6 text-center text-sm text-muted-foreground">
            Belum ada peserta terdaftar pada pertemuan seri ini.
          </p>
        ) : null}

        {!attendanceQuery.isLoading && rows.length > 0 ? (
          <div className="overflow-x-auto rounded-lg border border-border">
            <table className="w-full min-w-[640px] table-fixed text-sm">
              <thead className="border-b border-border bg-muted/40 text-left text-xs tracking-wide text-muted-foreground uppercase">
                <tr>
                  <th className="px-4 py-2.5 font-medium">Peserta</th>
                  <th className="w-[104px] px-3 py-2.5 text-right font-medium">Kehadiran</th>
                  <th className="w-[112px] px-3 py-2.5 text-right font-medium">Persentase</th>
                  <th className="w-[144px] px-3 py-2.5 font-medium">Status</th>
                  <th className="w-[132px] px-4 py-2.5 text-right font-medium">Sertifikat</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-border">
                {rows.map((row) => (
                  <tr key={attendanceRowKey(row)} className="hover:bg-muted/20">
                    <td className="px-4 py-2.5">
                      <div className="truncate font-medium" title={row.name || undefined}>
                        {row.name || '-'}
                      </div>
                      <div className="truncate text-xs text-muted-foreground" title={row.email}>
                        {row.email}
                      </div>
                    </td>
                    <td className="px-3 py-2.5 text-right whitespace-nowrap tabular-nums">
                      {row.attended_count} / {row.total_sessions}
                    </td>
                    <td className="px-3 py-2.5 text-right whitespace-nowrap tabular-nums">
                      {row.attendance_percent}%
                    </td>
                    <td className="px-3 py-2.5 whitespace-nowrap">
                      {row.eligible ? (
                        <Badge className="whitespace-nowrap bg-teal-700 text-white hover:bg-teal-700">
                          Lulus
                        </Badge>
                      ) : (
                        <Badge variant="secondary" className="whitespace-nowrap">
                          Belum memenuhi
                        </Badge>
                      )}
                    </td>
                    <td className="px-4 py-2.5 text-right whitespace-nowrap">
                      {row.certificate_id ? (
                        <Button
                          size="sm"
                          variant="outline"
                          disabled={downloadingId === row.certificate_id}
                          onClick={() => void handleDownloadPdf(row)}
                        >
                          <IconDownload className="mr-1 size-3.5" />
                          {downloadingId === row.certificate_id ? 'Mengunduh...' : 'PDF'}
                        </Button>
                      ) : (
                        <span className="text-xs text-muted-foreground">
                          {row.eligible ? 'Siap diterbitkan' : '-'}
                        </span>
                      )}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        ) : null}
      </CardContent>
    </Card>
  )
}
