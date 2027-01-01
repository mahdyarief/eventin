import { Award, CalendarDays, FileText, Lock, MapPin, Mic, Ticket, Video } from 'lucide-react'
import { useMutation, useQuery } from '@tanstack/react-query'
import { Link } from '@tanstack/react-router'
import { useState } from 'react'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Separator } from '@/components/ui/separator'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import type { PortalSeriesMaterial, PublicSeriesMeeting } from '@/lib/api/models/portal-series'
import { useOrganizer } from '@/lib/api/queries/organizer'
import { portalSeriesQueries } from '@/lib/api/queries/portal-series'
import { formatEventSchedule } from '@/lib/event-date'
import { formatPrice } from '@/lib/price'

import { BulkRegisterDialog } from './BulkRegisterDialog'
import { LoadState, PublicShell } from './public-shell'
import {
  httpStatusOf,
  isMeetingRegistrable,
  phaseLabel,
  policyLabel,
  presentMaterialResult,
  readableReason,
} from './series-helpers'
import { usePublicUser } from './use-public-user'

export function PublicSeriesPage({ slug }: { slug: string }) {
  const organizer = useOrganizer()
  const user = usePublicUser()
  const detail = useQuery(portalSeriesQueries.publicDetail(slug))
  const openMaterial = useMutation(portalSeriesQueries.openPublicMaterial(slug))
  const [bulkOpen, setBulkOpen] = useState(false)
  const [materialError, setMaterialError] = useState('')

  const series = detail.data
  const missing = httpStatusOf(detail.error) === 404
  const registrableCount =
    series?.meetings.filter((m) => isMeetingRegistrable(m.registration_state, m.phase)).length ?? 0

  function handleOpenMaterial(material: PortalSeriesMaterial) {
    setMaterialError('')
    openMaterial.mutate(material.id, {
      onSuccess: (result) => {
        try {
          presentMaterialResult(result)
        } catch (err) {
          setMaterialError(err instanceof Error ? err.message : 'Gagal membuka materi.')
        }
      },
      onError: (err) => setMaterialError(axiosErrorMessage(err)),
    })
  }

  return (
    <PublicShell detail>
      <title>{(series?.title ?? 'Kajian berseri') + ' · ' + organizer.app_name}</title>
      {!series ? (
        <LoadState
          pending={detail.isPending}
          missing={missing}
          retry={() => void detail.refetch()}
        />
      ) : (
        <div className="space-y-8">
          <section className="rounded-3xl bg-primary-deep p-6 text-white md:p-9">
            <div className="flex flex-wrap items-start justify-between gap-4">
              <div className="max-w-3xl space-y-3">
                <Badge variant="secondary" className="bg-white/15 text-white">
                  Kajian berseri
                </Badge>
                <h1 className="text-3xl font-extrabold tracking-tight wrap-anywhere sm:text-4xl">
                  {series.title}
                </h1>
                {series.description && (
                  <p className="text-sm leading-relaxed text-accent sm:text-base">
                    {series.description}
                  </p>
                )}
              </div>
              {registrableCount > 0 && (
                <Button
                  type="button"
                  className="bg-card font-bold text-foreground hover:bg-accent"
                  onClick={() => setBulkOpen(true)}
                >
                  Daftar semua ({registrableCount})
                </Button>
              )}
            </div>

            <div className="mt-6 flex flex-wrap items-center gap-3 text-sm text-accent">
              <span className="inline-flex items-center gap-1.5">
                <CalendarDays size={17} aria-hidden />
                {series.meetings.length} pertemuan
              </span>
              <Separator orientation="vertical" className="hidden h-4 bg-white/25 sm:block" />
              <span className="inline-flex items-center gap-1.5">
                <Award size={17} aria-hidden />
                {series.certificate_enabled
                  ? `Syarat sertifikat: hadir minimal ${series.threshold_percent}%`
                  : 'Sertifikat tidak diaktifkan'}
              </span>
            </div>
          </section>

          {series.syllabus && (
            <Card>
              <CardHeader>
                <CardTitle as="h2">Silabus</CardTitle>
              </CardHeader>
              <CardContent>
                <p className="text-sm leading-relaxed whitespace-pre-line text-foreground">
                  {series.syllabus}
                </p>
              </CardContent>
            </Card>
          )}

          {materialError && (
            <p role="alert" className="rounded-xl bg-destructive-soft p-3 text-sm text-destructive">
              {materialError}
            </p>
          )}

          <section className="space-y-4">
            <h2 className="text-2xl font-extrabold tracking-tight">Jadwal pertemuan</h2>
            <ul className="space-y-4">
              {series.meetings.map((meeting) => (
                <MeetingCard
                  key={meeting.event_id ?? meeting.slug}
                  meeting={meeting}
                  opening={openMaterial.isPending}
                  onOpenMaterial={handleOpenMaterial}
                />
              ))}
            </ul>
          </section>

          <BulkRegisterDialog
            open={bulkOpen}
            onOpenChange={setBulkOpen}
            seriesTitle={series.title}
            meetings={series.meetings}
            defaultName={user?.name ?? ''}
            defaultEmail={user?.email ?? ''}
          />
        </div>
      )}
    </PublicShell>
  )
}

function MeetingCard({
  meeting,
  opening,
  onOpenMaterial,
}: {
  meeting: PublicSeriesMeeting
  opening: boolean
  onOpenMaterial: (material: PortalSeriesMaterial) => void
}) {
  const isArchived = Boolean(meeting.is_archived || meeting.status === 'archived')
  const canRegister = !isArchived && isMeetingRegistrable(meeting.registration_state, meeting.phase)
  const pdfCount = meeting.materials.filter((m) => m.material_type === 'pdf').length
  const recordingCount = meeting.materials.filter((m) => m.material_type === 'recording').length

  return (
    <li className="rounded-2xl border border-border bg-card p-5 sm:p-6">
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div className="min-w-0 flex-1 space-y-2">
          <div className="flex flex-wrap items-center gap-2">
            <Badge variant="outline">P{meeting.position}</Badge>
            <Badge
              variant={meeting.phase === 'cancelled' ? 'destructive' : 'secondary'}
              appearance="light"
            >
              {phaseLabel(meeting.phase)}
            </Badge>
            {isArchived && <Badge variant="outline">Arsip</Badge>}
            <span className="text-xs font-medium text-muted-foreground">
              {readableReason(meeting.reason) || meeting.registration_state}
            </span>
          </div>
          <h3 className="text-xl font-extrabold tracking-tight wrap-anywhere">{meeting.title}</h3>
          <div className="flex flex-wrap gap-x-4 gap-y-1 text-sm text-muted-foreground">
            <span className="inline-flex items-center gap-1.5">
              <CalendarDays size={16} aria-hidden />
              {formatEventSchedule(meeting)}
            </span>
            {meeting.speaker && (
              <span className="inline-flex items-center gap-1.5">
                <Mic size={16} aria-hidden />
                {meeting.speaker}
              </span>
            )}
            {meeting.location && (
              <span className="inline-flex items-center gap-1.5">
                <MapPin size={16} aria-hidden />
                {meeting.location}
              </span>
            )}
            <span className="inline-flex items-center gap-1.5">
              <Ticket size={16} aria-hidden />
              HTM: {formatPrice(meeting.price)}
            </span>
          </div>
          {isArchived && (
            <p className="text-xs text-muted-foreground">
              Pertemuan telah diarsipkan. Ringkasan dan materi yang diizinkan tersedia di bawah.
            </p>
          )}
        </div>

        {!isArchived && (
          <Button asChild variant={canRegister ? 'primary' : 'outline'} size="sm">
            <Link to="/e/$slug" params={{ slug: meeting.slug }}>
              {canRegister ? 'Daftar' : 'Lihat detail'}
            </Link>
          </Button>
        )}
      </div>

      <div className="mt-4 space-y-2 border-t border-border pt-4">
        <div className="flex flex-wrap items-center gap-3 text-xs font-semibold text-muted-foreground">
          <span className="inline-flex items-center gap-1">
            <FileText size={15} aria-hidden />
            {pdfCount} PDF
          </span>
          <span className="inline-flex items-center gap-1">
            <Video size={15} aria-hidden />
            {recordingCount} rekaman
          </span>
        </div>

        {meeting.materials.length > 0 && (
          <ul className="grid gap-2 sm:grid-cols-2">
            {meeting.materials.map((material) => (
              <li
                key={material.id}
                className="flex items-center justify-between gap-2 rounded-lg border border-border bg-muted/50 px-3 py-2 text-xs"
              >
                <div className="min-w-0 flex-1">
                  <p className="truncate font-semibold text-foreground">{material.title}</p>
                  <p className="text-muted-foreground">
                    {policyLabel(material.access_policy)}
                    {!material.can_open && material.reason
                      ? ` · ${readableReason(material.reason)}`
                      : ''}
                  </p>
                </div>
                {material.can_open ? (
                  <Button
                    type="button"
                    size="sm"
                    variant="outline"
                    disabled={opening}
                    onClick={() => onOpenMaterial(material)}
                  >
                    Buka
                  </Button>
                ) : (
                  <Lock size={15} className="shrink-0 text-muted-foreground" aria-hidden />
                )}
              </li>
            ))}
          </ul>
        )}
      </div>
    </li>
  )
}
