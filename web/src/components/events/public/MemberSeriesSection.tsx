import { IconArrowRight, IconCalendarEvent } from '@tabler/icons-react'
import { useQuery } from '@tanstack/react-query'
import { Link } from '@tanstack/react-router'
import { useState } from 'react'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import type { MemberSeriesSummary } from '@/lib/api/models/portal-series'
import { portalSeriesQueries } from '@/lib/api/queries/portal-series'

import { MemberSeriesDetail } from './MemberSeriesDetail'
import {
  certificateStateLabel,
  formatMeetingDate,
  formatProgressSummary,
  httpStatusOf,
} from './series-helpers'

interface MemberSeriesSectionProps {
  userId: string
  selectedSeriesId?: string
  selectedPersonRef?: string
  onSelectDetail: (seriesId: string, personRef: string) => void
  onClearDetail: () => void
}

export function MemberSeriesSection({
  userId,
  selectedSeriesId,
  selectedPersonRef,
  onSelectDetail,
  onClearDetail,
}: MemberSeriesSectionProps) {
  const list = useQuery(portalSeriesQueries.memberList(userId))
  const [chosenPersonBySeries, setChosenPersonBySeries] = useState<Record<string, string>>({})

  const forbidden = httpStatusOf(list.error) === 403

  function renderContent() {
    if (list.isPending) {
      return (
        <p role="status" className="py-6 text-center text-sm text-[#526c66]">
          Memuat kajian berseri…
        </p>
      )
    }

    if (list.isError) {
      return (
        <div className="space-y-3 rounded-2xl border border-[#dbe5df] bg-white p-6 text-center">
          <p role="alert" className="text-sm text-[#982e10]">
            {forbidden
              ? 'Verifikasi email akun Anda untuk melihat progres kajian berseri.'
              : 'Kajian berseri gagal dimuat. Periksa koneksi internet Anda.'}
          </p>
          <Button type="button" variant="outline" size="sm" onClick={() => void list.refetch()}>
            Coba lagi
          </Button>
        </div>
      )
    }

    const items = list.data ?? []
    if (items.length === 0) {
      return (
        <div className="space-y-3 rounded-2xl border border-[#dbe5df] bg-white p-6 text-center text-sm text-[#526c66]">
          <p>Belum ada kajian berseri untuk email ini.</p>
          <Button asChild variant="outline" size="sm">
            <Link to="/">Lihat agenda acara</Link>
          </Button>
        </div>
      )
    }

    if (selectedSeriesId && selectedPersonRef) {
      const activeSeries = items.find((item) => item.id === selectedSeriesId)
      return (
        <MemberSeriesDetail
          userId={userId}
          seriesId={selectedSeriesId}
          personRef={selectedPersonRef}
          seriesTitle={activeSeries?.title ?? 'Kajian berseri'}
          onBack={onClearDetail}
        />
      )
    }

    return (
      <div className="grid gap-4 md:grid-cols-2">
        {items.map((series) => (
          <SeriesSummaryCard
            key={series.id}
            series={series}
            chosenPersonRef={chosenPersonBySeries[series.id]}
            onChoosePerson={(personRef) =>
              setChosenPersonBySeries((prev) => ({ ...prev, [series.id]: personRef }))
            }
            onOpenDetail={(personRef) => onSelectDetail(series.id, personRef)}
          />
        ))}
      </div>
    )
  }

  return (
    <section className="mt-9 space-y-4">
      <h2 className="text-2xl font-extrabold tracking-tight">Kajian berseri</h2>
      {renderContent()}
    </section>
  )
}

function SeriesSummaryCard({
  series,
  chosenPersonRef,
  onChoosePerson,
  onOpenDetail,
}: {
  series: MemberSeriesSummary
  chosenPersonRef?: string
  onChoosePerson: (personRef: string) => void
  onOpenDetail: (personRef: string) => void
}) {
  const activePerson =
    series.people.find((person) => person.person_ref === chosenPersonRef) ?? series.people[0]

  if (!activePerson) return null

  return (
    <Card className="min-w-0">
      <CardHeader className="space-y-3">
        <div className="flex flex-wrap items-start justify-between gap-2">
          <CardTitle className="text-lg wrap-anywhere">{series.title}</CardTitle>
          <Badge variant={activePerson.certificate ? 'primary' : 'outline'}>
            {certificateStateLabel(activePerson.progress, Boolean(activePerson.certificate))}
          </Badge>
        </div>

        {series.people.length > 1 ? (
          <Select value={activePerson.person_ref} onValueChange={onChoosePerson}>
            <SelectTrigger aria-label={`Pilih peserta untuk ${series.title}`} className="w-full">
              <SelectValue placeholder="Pilih anggota keluarga" />
            </SelectTrigger>
            <SelectContent>
              {series.people.map((person) => (
                <SelectItem key={person.person_ref} value={person.person_ref}>
                  {person.name}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        ) : (
          <p className="text-sm font-semibold text-[#086451]">{activePerson.name}</p>
        )}
      </CardHeader>

      <CardContent className="space-y-3">
        <p className="text-sm font-bold text-[#163a35]">
          {series.title} · {formatProgressSummary(activePerson.progress)}
        </p>

        {activePerson.unread_missed_count > 0 && (
          <p className="text-xs font-medium text-amber-800">
            {activePerson.unread_missed_count} materi terlewat belum dibuka
          </p>
        )}

        {activePerson.next_meeting && (
          <p className="flex items-start gap-1.5 text-xs text-[#526c66]">
            <IconCalendarEvent size={15} className="mt-0.5 shrink-0" aria-hidden />
            <span>
              Berikutnya: P{activePerson.next_meeting.position} · {activePerson.next_meeting.title}{' '}
              (
              {formatMeetingDate(
                activePerson.next_meeting.starts_at,
                activePerson.next_meeting.timezone,
              )}
              )
            </span>
          </p>
        )}

        <div className="flex flex-wrap gap-2 pt-1">
          <Button type="button" size="sm" onClick={() => onOpenDetail(activePerson.person_ref)}>
            Lihat progres & materi
            <IconArrowRight size={15} aria-hidden />
          </Button>
          {activePerson.next_meeting?.slug && (
            <Button asChild variant="outline" size="sm">
              <Link to="/e/$slug" params={{ slug: activePerson.next_meeting.slug }}>
                Pertemuan berikutnya
              </Link>
            </Button>
          )}
        </div>
      </CardContent>
    </Card>
  )
}
