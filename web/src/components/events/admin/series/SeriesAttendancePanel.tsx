import { IconAward, IconDownload } from '@tabler/icons-react'
import { useMutation, useQuery } from '@tanstack/react-query'
import { toast } from 'sonner'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import type { EventSeries } from '@/lib/api/models/series'
import { seriesQueries } from '@/lib/api/queries/series'

interface SeriesAttendancePanelProps {
  series: EventSeries
}

export function SeriesAttendancePanel({ series }: SeriesAttendancePanelProps) {
  const attendanceQuery = useQuery(seriesQueries.attendance(series.id))
  const issueMut = useMutation(seriesQueries.issueCertificates())

  const summary = attendanceQuery.data
  const rows = summary?.rows ?? []

  const handleIssue = () => {
    issueMut.mutate(series.id, {
      onSuccess: (certs) => {
        toast.success(`Sertifikat diproses (${certs.length} sertifikat terbit).`)
      },
      onError: (err) => toast.error(axiosErrorMessage(err)),
    })
  }

  return (
    <Card>
      <CardHeader className="flex flex-col items-start justify-between gap-3 px-5 py-4 sm:flex-row sm:items-center">
        <div className="min-w-0 flex-1 space-y-1">
          <CardTitle className="text-base">Rekap kehadiran & sertifikat</CardTitle>
          <CardDescription>
            Dihitung lintas pertemuan berdasarkan email ter-normalisasi. Ambang kelulusan saat ini:{' '}
            <strong className="tabular-nums">{series.certificate_threshold_percent}%</strong>.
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
        {summary ? (
          <div className="grid gap-3 sm:grid-cols-3">
            <div className="rounded-lg border border-border bg-muted/20 p-3.5">
              <p className="text-xs font-medium text-muted-foreground">Pertemuan aktif</p>
              <p className="mt-1 text-xl font-semibold tracking-tight tabular-nums">
                {summary.total_sessions}
              </p>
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
              <thead className="border-b border-border bg-muted/40 text-left text-xs uppercase tracking-wide text-muted-foreground">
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
                  <tr key={row.email} className="hover:bg-muted/20">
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
                        <Button asChild size="sm" variant="outline">
                          <a
                            href={seriesQueries.certificatePdfUrl(series.id, row.certificate_id)}
                            target="_blank"
                            rel="noreferrer"
                          >
                            <IconDownload className="mr-1 size-3.5" />
                            PDF
                          </a>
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
