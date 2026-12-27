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

  const activeSeries = detailQuery.data ?? items.find((item) => item.id === activeId) ?? null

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
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight">Kajian berseri & sertifikat</h1>
          <p className="text-sm text-muted-foreground">
            Kelompokkan pertemuan berseri, pantau kehadiran lintas acara, dan terbitkan sertifikat
            PDF otomatis.
          </p>
        </div>
        <Button onClick={openCreate}>
          <IconPlus className="mr-1.5 size-4" />
          Seri baru
        </Button>
      </div>

      <div className="grid gap-6 lg:grid-cols-[300px_1fr]">
        <Card className="h-fit">
          <CardHeader className="pb-3">
            <CardTitle className="text-base">Daftar seri</CardTitle>
            <CardDescription>{items.length} seri kajian</CardDescription>
          </CardHeader>
          <CardContent className="space-y-2">
            {listQuery.isLoading ? (
              <p className="py-4 text-center text-sm text-muted-foreground">Memuat...</p>
            ) : null}
            {!listQuery.isLoading && items.length === 0 ? (
              <p className="rounded-md border border-dashed px-3 py-6 text-center text-sm text-muted-foreground">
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
                      className={`w-full rounded-md border px-3 py-2.5 text-left transition-colors ${
                        selected
                          ? 'border-teal-700 bg-teal-50/60 dark:bg-teal-950/30'
                          : 'hover:bg-muted/50'
                      }`}
                    >
                      <div className="flex items-start justify-between gap-2">
                        <span className="text-sm font-medium leading-tight">{item.title}</span>
                        <Badge variant="outline" className="shrink-0">
                          {item.certificate_threshold_percent}%
                        </Badge>
                      </div>
                      <p className="mt-1 text-xs text-muted-foreground">
                        {item.events_count} pertemuan · {item.certificates_count} sertifikat
                      </p>
                    </button>
                  )
                })
              : null}
          </CardContent>
        </Card>

        <div className="space-y-4">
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
                <CardHeader className="flex flex-row flex-wrap items-start justify-between gap-4 space-y-0">
                  <div>
                    <CardTitle>{activeSeries.title}</CardTitle>
                    <CardDescription className="mt-1">
                      {activeSeries.description || `Slug: ${activeSeries.slug}`}
                    </CardDescription>
                  </div>
                  <div className="flex items-center gap-2">
                    <Button size="sm" variant="outline" onClick={() => openEdit(activeSeries)}>
                      <IconPencil className="mr-1.5 size-3.5" />
                      Edit
                    </Button>
                    <Button
                      size="sm"
                      variant="outline"
                      className="text-destructive"
                      onClick={() => handleDelete(activeSeries)}
                      disabled={deleteMut.isPending}
                    >
                      <IconTrash className="mr-1.5 size-3.5" />
                      Hapus
                    </Button>
                  </div>
                </CardHeader>
              </Card>

              <Tabs defaultValue="attendance" className="space-y-4">
                <TabsList>
                  <TabsTrigger value="attendance">Kehadiran & sertifikat</TabsTrigger>
                  <TabsTrigger value="events">Pertemuan ({activeSeries.events_count})</TabsTrigger>
                </TabsList>
                <TabsContent value="attendance">
                  <SeriesAttendancePanel series={activeSeries} />
                </TabsContent>
                <TabsContent value="events">
                  <SeriesEventsPanel series={activeSeries} />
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
