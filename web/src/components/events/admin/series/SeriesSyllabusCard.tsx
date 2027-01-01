import { useMutation } from '@tanstack/react-query'
import { useEffect, useState } from 'react'
import { toast } from 'sonner'

import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import type { EventSeries } from '@/lib/api/models/series'
import { seriesQueries } from '@/lib/api/queries/series'

interface SeriesSyllabusCardProps {
  series: EventSeries
  serverSyllabus: string
}

export function SeriesSyllabusCard({ series, serverSyllabus }: SeriesSyllabusCardProps) {
  const updateSeriesMut = useMutation(seriesQueries.update())
  const [syllabus, setSyllabus] = useState(serverSyllabus)

  useEffect(() => {
    setSyllabus(serverSyllabus)
  }, [series.id, serverSyllabus])

  const syllabusDirty = syllabus !== serverSyllabus

  const handleSaveSyllabus = () => {
    updateSeriesMut.mutate(
      {
        id: series.id,
        body: {
          slug: series.slug,
          title: series.title,
          description: series.description,
          syllabus: syllabus.trim(),
          is_public: series.is_public ?? false,
          certificate_threshold_percent: series.certificate_threshold_percent,
          certificate_enabled: series.certificate_enabled,
          certificate_signer_name: series.certificate_signer_name,
          certificate_signer_title: series.certificate_signer_title,
          theme_color: series.theme_color,
        },
      },
      {
        onSuccess: () => toast.success('Silabus seri disimpan.'),
        onError: (err) => toast.error(axiosErrorMessage(err)),
      },
    )
  }

  return (
    <Card>
      <CardHeader className="flex flex-col items-start justify-between gap-3 px-5 py-4 sm:flex-row sm:items-center">
        <div className="space-y-1">
          <CardTitle as="h2" className="text-base">
            Silabus seri
          </CardTitle>
          <CardDescription>
            Teks pengantar publik untuk seri ini. Maksimal 10.000 karakter.
          </CardDescription>
        </div>
        <Button
          size="sm"
          onClick={handleSaveSyllabus}
          disabled={updateSeriesMut.isPending || !syllabusDirty}
        >
          {updateSeriesMut.isPending ? 'Menyimpan…' : 'Simpan silabus'}
        </Button>
      </CardHeader>
      <CardContent className="space-y-2 p-5">
        <Label htmlFor="series-syllabus" className="sr-only">
          Silabus seri
        </Label>
        <Textarea
          id="series-syllabus"
          rows={5}
          maxLength={10000}
          value={syllabus}
          onChange={(e) => setSyllabus(e.target.value)}
          placeholder="Tulis pengantar materi, tujuan pembelajaran, atau ringkasan pokok bahasan seri kajian ini…"
        />
        <p className="text-right text-xs text-muted-foreground tabular-nums">
          {syllabus.length.toLocaleString('id-ID')} / 10.000 karakter
        </p>
      </CardContent>
    </Card>
  )
}
