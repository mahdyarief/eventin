import { IconAward, IconPencil, IconPlus, IconTrash } from '@tabler/icons-react'
import { useMutation, useQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { toast } from 'sonner'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import type { EventSeries } from '@/lib/api/models/series'
import { seriesQueries } from '@/lib/api/queries/series'

import { SeriesAttendancePanel } from './SeriesAttendancePanel'
import { SeriesEventsPanel } from './SeriesEventsPanel'
import { SeriesFormDialog } from './SeriesFormDialog'

export function SeriesPage() {
  const [selectedId, setSelectedId] = useState<string>('')
  const [dialogOpen, setDialogOpen] = useState(false)
  const [editing, setEditing] = useState<EventSeries | null>(null)

  const listQuery = useQuery(seriesQueries.list({ limit: 50, offset: 0 }))
  const items = listQuery.data?.data ?? []

  const activeId = selectedId || items[0]?.id || ''
  const detailQuery = useQuery(seriesQueries.detail(activeId))
  const deleteMut = useMutation(seriesQueries.delete())

  const detailSeries = detailQuery.data ?? null
  const activeSeries = detailSeries ?? items.find((item) => item.id === activeId) ?? null

  const openCreate = () => {
    setEditing(null)
    setDialogOpen(true)
  }

  const openEdit = (series: EventSeries) => {
    setEditing(series)
    setDialogOpen(true)
  }

  const handleDelete = (series: EventSeries) => {
    if (!window.confirm(`Hapus seri "${series.title}"?`)) return
    deleteMut.mutate(series.id, {
      onSuccess: () => {
        toast.success('Seri kajian dihapus.')
        if (activeId === series.id) {
          setSelectedId('')
        }
      },
      onError: (err) => toast.error(axiosErrorMessage(err)),
    })
  }

  return (
    <div className="space-y-4">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="min-w-0">
          <h1 className="text-2xl font-semibold tracking-tight">Kajian berseri & sertifikat</h1>
          <p className="mt-0.5 text-sm text-muted-foreground">
            Kelompokkan pertemuan berseri, pantau kehadiran lintas acara, dan terbitkan sertifikat
            PDF secara manual.
          </p>
        </div>
        <Button className="shrink-0" onClick={openCreate}>
          <IconPlus className="mr-1.5 size-4" />
          Seri baru
        </Button>
      </div>

      <div className="grid grid-cols-1 gap-4 lg:grid-cols-[280px_minmax(0,1fr)]">
        <Card className="h-fit">
          <CardHeader className="flex-col items-start gap-0.5 px-4 py-3.5">
            <CardTitle className="text-base">Daftar seri</CardTitle>
            <CardDescription className="text-xs tabular-nums">
              {items.length} seri kajian
            </CardDescription>
          </CardHeader>
          <CardContent className="space-y-2 p-3">
            {listQuery.isLoading ? (
              <p className="py-4 text-center text-sm text-muted-foreground">Memuat...</p>
            ) : null}
            {!listQuery.isLoading && items.length === 0 ? (
              <p className="rounded-lg border border-dashed px-3 py-6 text-center text-sm text-muted-foreground">
                Belum ada seri kajian. Buat seri pertama Anda.
              </p>
            ) : null}
            {!listQuery.isLoading && items.length > 0
              ? items.map((item) => {
                  const selected = item.id === activeId
                  return (
                    <button
                      key={item.id}
                      type="button"
                      onClick={() => setSelectedId(item.id)}
                      className={`w-full rounded-lg border px-3 py-2.5 text-left transition-colors ${
                        selected
                          ? 'border-teal-700 bg-teal-50/60 dark:bg-teal-950/30'
                          : 'border-border hover:bg-muted/50'
                      }`}
                    >
                      <div className="flex items-start justify-between gap-2">
                        <span className="min-w-0 flex-1 text-sm leading-snug font-medium">
                          {item.title}
                        </span>
                        <Badge
                          variant="outline"
                          className="shrink-0 whitespace-nowrap tabular-nums"
                        >
                          {item.certificate_threshold_percent}%
                        </Badge>
                      </div>
                      <p className="mt-1 text-xs text-muted-foreground tabular-nums">
                        {item.events_count} pertemuan · {item.certificates_count} sertifikat
                      </p>
                    </button>
                  )
                })
              : null}
          </CardContent>
        </Card>

        <div className="min-w-0 space-y-4">
          {!activeSeries ? (
            <Card>
              <CardContent className="flex flex-col items-center justify-center py-16 text-center">
                <IconAward className="mb-3 size-10 text-muted-foreground/60" />
                <p className="text-sm font-medium">Pilih atau buat seri kajian</p>
                <p className="mt-1 text-xs text-muted-foreground">
                  Detail pertemuan dan rekap sertifikat akan tampil di sini.
                </p>
              </CardContent>
            </Card>
          ) : (
            <>
              <Card>
                <CardHeader className="flex flex-col items-start justify-between gap-3 border-b-0 px-5 py-4 sm:flex-row sm:items-center">
                  <div className="min-w-0 flex-1 space-y-1">
                    <CardTitle className="text-lg leading-snug">{activeSeries.title}</CardTitle>
                    <CardDescription className="truncate">
                      {activeSeries.description || `Slug: ${activeSeries.slug}`}
                    </CardDescription>
                  </div>
                  <div className="flex shrink-0 items-center gap-2">
                    <Button size="sm" variant="outline" onClick={() => openEdit(activeSeries)}>
                      <IconPencil className="mr-1.5 size-3.5" />
                      Edit
                    </Button>
                    <Button
                      size="sm"
                      variant="outline"
                      className="text-destructive hover:text-destructive"
                      onClick={() => handleDelete(activeSeries)}
                      disabled={deleteMut.isPending}
                    >
                      <IconTrash className="mr-1.5 size-3.5" />
                      Hapus
                    </Button>
                  </div>
                </CardHeader>
              </Card>

              <Tabs defaultValue="attendance" className="gap-4">
                <TabsList className="h-10 w-fit max-w-full justify-start border border-border/60 bg-muted/60 p-1">
                  <TabsTrigger value="attendance">Kehadiran & sertifikat</TabsTrigger>
                  <TabsTrigger value="events">
                    Pertemuan (<span className="tabular-nums">{activeSeries.events_count}</span>)
                  </TabsTrigger>
                </TabsList>
                <TabsContent value="attendance">
                  <SeriesAttendancePanel series={activeSeries} />
                </TabsContent>
                <TabsContent value="events">
                  {detailQuery.isLoading ? (
                    <Card>
                      <CardContent className="py-10 text-center text-sm text-muted-foreground">
                        Memuat detail pertemuan seri...
                      </CardContent>
                    </Card>
                  ) : null}
                  {!detailQuery.isLoading && (detailQuery.isError || !detailSeries) ? (
                    <Card>
                      <CardContent className="flex flex-col items-center gap-3 py-10 text-center">
                        <p className="text-sm text-destructive">
                          Gagal memuat detail pertemuan seri. Penyimpanan dinonaktifkan agar relasi
                          acara tidak tertimpa.
                        </p>
                        <Button
                          size="sm"
                          variant="outline"
                          onClick={() => void detailQuery.refetch()}
                        >
                          Coba lagi
                        </Button>
                      </CardContent>
                    </Card>
                  ) : null}
                  {!detailQuery.isLoading && !detailQuery.isError && detailSeries ? (
                    <SeriesEventsPanel series={detailSeries} />
                  ) : null}
                </TabsContent>
              </Tabs>
            </>
          )}
        </div>
      </div>

      {dialogOpen ? (
        <SeriesFormDialog
          open={dialogOpen}
          series={editing}
          onClose={() => setDialogOpen(false)}
          onSaved={(saved) => setSelectedId(saved.id)}
        />
      ) : null}
    </div>
  )
}
