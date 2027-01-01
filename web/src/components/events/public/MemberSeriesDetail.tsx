import { ArrowLeft, Award, Check, Download, FileText, Lock, Video } from 'lucide-react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Link } from '@tanstack/react-router'
import { useState } from 'react'

import { LoadingState } from '@/components/block/common/loading-state'
import { downloadBlob } from '@/components/events/admin/download-blob'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import type {
  MemberSeriesCertificate,
  MemberSeriesMeeting,
  PortalSeriesMaterial,
} from '@/lib/api/models/portal-series'
import { portalSeriesQueries } from '@/lib/api/queries/portal-series'
import { formatEventSchedule } from '@/lib/event-date'
import { formatPrice } from '@/lib/price'

import {
  attendanceStatusLabel,
  certificateStateLabel,
  formatProgressSummary,
  formatShortDateTime,
  policyLabel,
  presentMaterialResult,
  readableReason,
  statusBadgeVariant,
} from './series-helpers'

type FilterKey = 'all' | 'attended' | 'missed' | 'upcoming' | 'cancelled'

interface MemberSeriesDetailProps {
  userId: string
  seriesId: string
  personRef: string
  seriesTitle: string
  onBack: () => void
}

function matchesFilter(meeting: MemberSeriesMeeting, filter: FilterKey): boolean {
  switch (filter) {
    case 'attended':
      return meeting.status === 'attended'
    case 'missed':
      return meeting.status === 'missed'
    case 'upcoming':
      return meeting.status === 'upcoming' || meeting.status === 'ongoing'
    case 'cancelled':
      return meeting.status === 'cancelled_event' || meeting.status === 'cancelled_registration'
    default:
      return true
  }
}

export function MemberSeriesDetail({
  userId,
  seriesId,
  personRef,
  seriesTitle,
  onBack,
}: MemberSeriesDetailProps) {
  const queryClient = useQueryClient()
  const [filter, setFilter] = useState<FilterKey>('all')
  const [actionError, setActionError] = useState('')

  const detail = useQuery(portalSeriesQueries.memberDetail(userId, seriesId, personRef))
  const openMaterial = useMutation(portalSeriesQueries.openMemberMaterial(seriesId, personRef))
  const downloadCert = useMutation(portalSeriesQueries.downloadCertificate(seriesId, personRef))

  function refreshSeries() {
    void queryClient.invalidateQueries({ queryKey: ['portal-series', 'member', userId] })
    void queryClient.invalidateQueries({
      queryKey: ['portal-series', 'member-detail', userId, seriesId, personRef],
    })
  }

  function handleOpenMaterial(material: PortalSeriesMaterial) {
    setActionError('')
    openMaterial.mutate(material.id, {
      onSuccess: (result) => {
        try {
          presentMaterialResult(result)
          refreshSeries()
        } catch (err) {
          setActionError(err instanceof Error ? err.message : 'Gagal membuka materi.')
        }
      },
      onError: (err) => setActionError(axiosErrorMessage(err)),
    })
  }

  function handleDownloadCert(cert: MemberSeriesCertificate) {
    setActionError('')
    downloadCert.mutate(cert.id, {
      onSuccess: (blob) => downloadBlob(blob, `sertifikat-${cert.certificate_number}.pdf`),
      onError: (err) => setActionError(axiosErrorMessage(err)),
    })
  }

  if (detail.isPending) {
    return <LoadingState label="Memuat progres kajian berseri…" />
  }

  if (detail.isError || !detail.data) {
    return (
      <Card>
        <CardContent className="space-y-3 py-6 text-center">
          <p role="alert" className="text-sm text-destructive">
            {axiosErrorMessage(detail.error) || 'Detail kajian berseri gagal dimuat.'}
          </p>
          <div className="flex justify-center gap-2">
            <Button type="button" variant="outline" size="sm" onClick={() => void detail.refetch()}>
              Coba lagi
            </Button>
            <Button type="button" variant="ghost" size="sm" onClick={onBack}>
              Kembali
            </Button>
          </div>
        </CardContent>
      </Card>
    )
  }

  const data = detail.data
  const certificate = data.certificate ?? null
  const meetings = data.meetings ?? []
  const progress = data.progress
  const fallbackCertLabel = certificate ? 'Sertifikat terbit' : 'Progres belum tersedia'
  const certLabel = progress
    ? certificateStateLabel(progress, Boolean(certificate))
    : fallbackCertLabel
  const filteredMeetings = meetings.filter((meeting) => matchesFilter(meeting, filter))
  const missedMaterials = meetings
    .filter((meeting) => meeting.status === 'missed')
    .flatMap((meeting) =>
      (meeting.materials ?? [])
        .filter((material) => !material.last_accessed_at)
        .map((material) => ({ meeting, material })),
    )
  const accessedMaterials = meetings.flatMap((meeting) =>
    (meeting.materials ?? [])
      .filter((material) => Boolean(material.last_accessed_at))
      .map((material) => ({ meeting, material })),
  )

  return (
    <div className="space-y-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <Button type="button" variant="outline" size="sm" onClick={onBack}>
          <ArrowLeft size={16} aria-hidden />
          Semua seri
        </Button>
        {data.slug && (
          <Button asChild variant="ghost" size="sm">
            <Link to="/s/$slug" params={{ slug: data.slug }}>
              Halaman seri publik
            </Link>
          </Button>
        )}
      </div>

      <Card>
        <CardHeader className="space-y-1">
          <CardTitle className="text-xl">{data.title || seriesTitle}</CardTitle>
          <p className="text-sm font-semibold text-primary">{data.name || 'Peserta'}</p>
        </CardHeader>
        <CardContent className="space-y-4">
          <p className="text-sm font-bold text-foreground">
            {data.title || seriesTitle}
            {progress ? ` · ${formatProgressSummary(progress)}` : ''}
          </p>
          <div className="flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
            <Badge variant={certificate ? 'primary' : 'outline'}>{certLabel}</Badge>
            {progress && <span>Selesai: {progress.completed_count ?? 0} pertemuan</span>}
          </div>

          {data.identity_conflict && (
            <p role="alert" className="rounded-lg bg-warning-soft p-3 text-xs text-warning">
              Terdeteksi nama ganda aktif pada email ini. Hubungi panitia untuk merapikan data
              peserta agar progres dan sertifikat dapat diproses.
            </p>
          )}

          {certificate && (
            <div className="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-border bg-muted/50 p-4">
              <div className="space-y-1">
                <p className="flex items-center gap-1.5 text-sm font-bold text-foreground">
                  <Award size={17} aria-hidden />
                  Sertifikat #{certificate.certificate_number}
                </p>
                <p className="text-xs text-muted-foreground">
                  Diterbitkan {formatShortDateTime(certificate.issued_at)}
                </p>
                {certificate.attended_count !== undefined &&
                  certificate.total_sessions !== undefined && (
                    <p className="text-xs text-muted-foreground">
                      Kehadiran saat sertifikat terbit: {certificate.attended_count}/
                      {certificate.total_sessions}
                      {certificate.attendance_percent != null
                        ? ` (${Math.round(certificate.attendance_percent)}%)`
                        : ''}
                    </p>
                  )}
              </div>
              <Button
                type="button"
                size="sm"
                disabled={downloadCert.isPending}
                onClick={() => handleDownloadCert(certificate)}
              >
                <Download size={15} aria-hidden />
                {downloadCert.isPending ? 'Mengunduh…' : 'Unduh PDF'}
              </Button>
            </div>
          )}

          {data.syllabus && (
            <div className="border-t border-border pt-3">
              <p className="text-xs font-bold text-muted-foreground">Silabus</p>
              <p className="mt-1 text-sm whitespace-pre-line text-foreground">{data.syllabus}</p>
            </div>
          )}
        </CardContent>
      </Card>

      {actionError && (
        <p role="alert" className="rounded-xl bg-destructive-soft p-3 text-sm text-destructive">
          {actionError}
        </p>
      )}

      {missedMaterials.length > 0 && (
        <Card>
          <CardHeader>
            <CardTitle className="text-base">Materi terlewat</CardTitle>
          </CardHeader>
          <CardContent>
            <ul className="space-y-2">
              {missedMaterials.map(({ meeting, material }) => (
                <MaterialRow
                  key={`${meeting.event_id}-${material.id}`}
                  sourceLabel={`P${meeting.position}`}
                  material={material}
                  opening={openMaterial.isPending}
                  onOpen={() => handleOpenMaterial(material)}
                />
              ))}
            </ul>
          </CardContent>
        </Card>
      )}

      {accessedMaterials.length > 0 && (
        <Card>
          <CardHeader>
            <CardTitle className="text-base">Sudah diakses</CardTitle>
          </CardHeader>
          <CardContent>
            <ul className="space-y-2">
              {accessedMaterials.map(({ meeting, material }) => (
                <li
                  key={`${meeting.event_id}-${material.id}`}
                  className="flex flex-wrap items-center justify-between gap-2 rounded-lg border border-border bg-muted/50 px-3 py-2.5 text-sm"
                >
                  <div className="min-w-0 flex-1">
                    <p className="flex items-center gap-1.5 font-semibold text-foreground wrap-anywhere">
                      <Check size={15} className="shrink-0 text-primary" aria-hidden />
                      {material.title}
                    </p>
                    <p className="text-xs text-muted-foreground">
                      P{meeting.position} · terakhir dibuka{' '}
                      {material.last_accessed_at
                        ? formatShortDateTime(material.last_accessed_at)
                        : '—'}
                    </p>
                  </div>
                  {material.can_open && (
                    <Button
                      type="button"
                      variant="outline"
                      size="sm"
                      disabled={openMaterial.isPending}
                      onClick={() => handleOpenMaterial(material)}
                    >
                      Buka lagi
                    </Button>
                  )}
                </li>
              ))}
            </ul>
          </CardContent>
        </Card>
      )}

      <section className="space-y-3">
        <Tabs value={filter} onValueChange={(value) => setFilter(value as FilterKey)}>
          <TabsList className="flex h-auto flex-wrap justify-start">
            <TabsTrigger value="all">Semua ({meetings.length})</TabsTrigger>
            <TabsTrigger value="attended">Hadir</TabsTrigger>
            <TabsTrigger value="missed">Terlewat</TabsTrigger>
            <TabsTrigger value="upcoming">Mendatang</TabsTrigger>
            <TabsTrigger value="cancelled">Batal</TabsTrigger>
          </TabsList>
        </Tabs>

        {filteredMeetings.length === 0 ? (
          <p className="rounded-xl border border-border bg-card p-6 text-center text-sm text-muted-foreground">
            Tidak ada pertemuan pada filter ini.
          </p>
        ) : (
          <ul className="space-y-3">
            {filteredMeetings.map((meeting) => (
              <li
                key={meeting.event_id}
                className="space-y-3 rounded-2xl border border-border bg-card p-4 sm:p-5"
              >
                <div className="flex flex-wrap items-start justify-between gap-2">
                  <div className="min-w-0 space-y-1">
                    <div className="flex flex-wrap items-center gap-2">
                      <Badge variant="outline">P{meeting.position}</Badge>
                      <Badge variant={statusBadgeVariant(meeting.status)}>
                        {attendanceStatusLabel(meeting.status)}
                      </Badge>
                      {meeting.reason && (
                        <span className="text-xs text-muted-foreground">
                          {readableReason(meeting.reason)}
                        </span>
                      )}
                    </div>
                    <h4 className="font-bold text-foreground wrap-anywhere">
                      {meeting.slug && !meeting.is_private ? (
                        <Link
                          to="/e/$slug"
                          params={{ slug: meeting.slug }}
                          className="hover:underline"
                        >
                          {meeting.title}
                        </Link>
                      ) : (
                        meeting.title
                      )}
                    </h4>
                    <p className="text-xs text-muted-foreground">
                      {formatEventSchedule(meeting)}
                      {meeting.location ? ` · ${meeting.location}` : ''}
                      {/* A private meeting hidden from this member has no slug; its price stays hidden too. */}
                      {meeting.slug && ` · HTM: ${formatPrice(meeting.price)}`}
                    </p>
                  </div>
                </div>

                {(meeting.materials ?? []).length > 0 && (
                  <ul className="space-y-2 border-t border-border pt-3">
                    {(meeting.materials ?? []).map((material) => (
                      <MaterialRow
                        key={material.id}
                        material={material}
                        opening={openMaterial.isPending}
                        onOpen={() => handleOpenMaterial(material)}
                      />
                    ))}
                  </ul>
                )}
              </li>
            ))}
          </ul>
        )}
      </section>
    </div>
  )
}

function MaterialRow({
  material,
  sourceLabel,
  opening,
  onOpen,
}: {
  material: PortalSeriesMaterial
  sourceLabel?: string
  opening: boolean
  onOpen: () => void
}) {
  return (
    <li className="flex flex-wrap items-center justify-between gap-2 rounded-lg border border-border bg-muted/50 px-3 py-2 text-sm">
      <div className="min-w-0 flex-1">
        <p className="flex items-center gap-1.5 font-semibold text-foreground wrap-anywhere">
          {material.material_type === 'pdf' ? (
            <FileText size={16} className="shrink-0 text-primary" aria-hidden />
          ) : (
            <Video size={16} className="shrink-0 text-primary" aria-hidden />
          )}
          {material.title}
        </p>
        <p className="text-xs text-muted-foreground">
          {[
            sourceLabel,
            policyLabel(material.access_policy),
            !material.can_open ? readableReason(material.reason) : '',
          ]
            .filter(Boolean)
            .join(' · ')}
        </p>
      </div>
      {material.can_open ? (
        <Button type="button" size="sm" variant="outline" disabled={opening} onClick={onOpen}>
          Buka
        </Button>
      ) : (
        <span className="inline-flex items-center gap-1 text-xs text-muted-foreground">
          <Lock size={14} aria-hidden />
          Terkunci
        </span>
      )}
    </li>
  )
}
