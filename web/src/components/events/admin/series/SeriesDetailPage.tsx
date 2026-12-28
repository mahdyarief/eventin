import { IconArrowLeft, IconCopy, IconPencil, IconRefresh, IconTrash } from '@tabler/icons-react'
import { useMutation, useQuery } from '@tanstack/react-query'
import { Link, useNavigate } from '@tanstack/react-router'
import { MoreHorizontal } from 'lucide-react'
import { useState } from 'react'
import { toast } from 'sonner'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import { seriesQueries } from '@/lib/api/queries/series'

import { getSeriesVisibilityMeta, SERIES_DETAIL_TABS, type SeriesDetailTab } from './series-display'
import { SeriesAttendancePanel } from './SeriesAttendancePanel'
import { SeriesEventsPanel } from './SeriesEventsPanel'
import { SeriesFormDialog } from './SeriesFormDialog'
import { SeriesMaterialsPanel } from './SeriesMaterialsPanel'
import { SeriesMatrixPanel } from './SeriesMatrixPanel'

interface SeriesDetailPageProps {
  seriesId: string
  tab?: SeriesDetailTab
  onTabChange: (next: SeriesDetailTab) => void
}

export function SeriesDetailPage({
  seriesId,
  tab = 'meetings',
  onTabChange,
}: SeriesDetailPageProps) {
  const navigate = useNavigate()
  const [editOpen, setEditOpen] = useState(false)

  const detailQuery = useQuery(seriesQueries.detail(seriesId))
  const deleteMut = useMutation(seriesQueries.delete())
  const series = detailQuery.data

  const handleCopyPublicLink = async () => {
    if (!series) return
    const visibility = getSeriesVisibilityMeta(series)
    if (!visibility.isPublic) {
      toast.error(visibility.reasonText)
      return
    }
    const url = `${window.location.origin}/s/${series.slug}`
    try {
      await navigator.clipboard.writeText(url)
      toast.success('Tautan publik seri disalin.')
    } catch {
      toast.error('Gagal menyalin tautan publik.')
    }
  }

  const handleDelete = () => {
    if (!series) return
    if (
      !window.confirm(
        `Hapus seri "${series.title}"? Seri yang memiliki riwayat selesai, check-in, atau sertifikat akan ditolak server.`,
      )
    ) {
      return
    }
    deleteMut.mutate(series.id, {
      onSuccess: () => {
        toast.success('Seri kajian dihapus.')
        void navigate({ to: '/series' })
      },
      onError: (err) => toast.error(axiosErrorMessage(err)),
    })
  }

  if (detailQuery.isLoading) {
    return (
      <Card>
        <CardContent className="py-14 text-center text-sm text-muted-foreground">
          Memuat detail seri kajian...
        </CardContent>
      </Card>
    )
  }

  if (detailQuery.isError || !series) {
    return (
      <Card>
        <CardContent className="flex flex-col items-center gap-3 py-14 text-center">
          <p className="text-sm text-destructive">
            {detailQuery.error ? axiosErrorMessage(detailQuery.error) : 'Seri tidak ditemukan.'}
          </p>
          <div className="flex items-center gap-2">
            <Button size="sm" variant="outline" asChild>
              <Link to="/series">Kembali ke daftar</Link>
            </Button>
            <Button size="sm" onClick={() => void detailQuery.refetch()}>
              Coba lagi
            </Button>
          </div>
        </CardContent>
      </Card>
    )
  }

  const visibility = getSeriesVisibilityMeta(series)
  const completedCount = (series.events ?? []).filter(
    (item) => Boolean(item.completed_at) || item.status === 'archived',
  ).length

  return (
    <div className="min-w-0 space-y-4 overflow-x-hidden">
      <div className="flex items-center gap-2">
        <Button size="sm" variant="ghost" asChild>
          <Link to="/series">
            <IconArrowLeft className="mr-1 size-4" />
            Daftar seri
          </Link>
        </Button>
      </div>

      <Card>
        <CardHeader className="flex flex-col items-start justify-between gap-3 px-5 py-4 sm:flex-row sm:items-center">
          <div className="min-w-0 flex-1 space-y-1">
            <div className="flex flex-wrap items-center gap-2">
              <CardTitle className="text-xl leading-snug">{series.title}</CardTitle>
              <Badge
                variant="outline"
                className={
                  visibility.isPublic
                    ? 'border-teal-300 bg-teal-50 text-teal-800 dark:border-teal-800 dark:bg-teal-950/40 dark:text-teal-300'
                    : 'border-amber-300 bg-amber-50 text-amber-800 dark:border-amber-800 dark:bg-amber-950/40 dark:text-amber-300'
                }
              >
                {visibility.label}
              </Badge>
            </div>
            <CardDescription className="truncate">
              {series.description || `Slug: ${series.slug}`}
            </CardDescription>
            {!visibility.isPublic ? (
              <p className="text-xs text-amber-700 dark:text-amber-300">{visibility.reasonText}</p>
            ) : null}
          </div>

          <div className="flex shrink-0 items-center gap-2">
            <Button size="sm" variant="outline" onClick={() => setEditOpen(true)}>
              <IconPencil className="mr-1.5 size-3.5" />
              Edit
            </Button>
            <DropdownMenu>
              <DropdownMenuTrigger asChild>
                <Button size="sm" variant="outline" className="px-2" aria-label="Menu aksi seri">
                  <MoreHorizontal />
                </Button>
              </DropdownMenuTrigger>
              <DropdownMenuContent align="end" className="w-52">
                <DropdownMenuGroup>
                  <DropdownMenuItem
                    disabled={!visibility.isPublic}
                    onSelect={() => void handleCopyPublicLink()}
                  >
                    <IconCopy className="size-4" />
                    Salin tautan publik
                  </DropdownMenuItem>
                  <DropdownMenuItem onSelect={() => void detailQuery.refetch()}>
                    <IconRefresh className="size-4" />
                    Segarkan data
                  </DropdownMenuItem>
                </DropdownMenuGroup>
                <DropdownMenuSeparator />
                <DropdownMenuGroup>
                  <DropdownMenuItem
                    variant="destructive"
                    disabled={deleteMut.isPending}
                    onSelect={handleDelete}
                  >
                    <IconTrash className="size-4" />
                    Hapus seri
                  </DropdownMenuItem>
                </DropdownMenuGroup>
              </DropdownMenuContent>
            </DropdownMenu>
          </div>
        </CardHeader>

        <CardContent className="grid gap-3 border-t px-5 py-3.5 sm:grid-cols-4">
          <div>
            <p className="text-xs text-muted-foreground">Pertemuan</p>
            <p className="text-lg font-semibold tabular-nums">{series.events_count}</p>
          </div>
          <div>
            <p className="text-xs text-muted-foreground">Selesai</p>
            <p className="text-lg font-semibold tabular-nums">{completedCount}</p>
          </div>
          <div>
            <p className="text-xs text-muted-foreground">Ambang sertifikat</p>
            <p className="text-lg font-semibold tabular-nums">
              {series.certificate_threshold_percent}%
            </p>
          </div>
          <div>
            <p className="text-xs text-muted-foreground">Sertifikat terbit</p>
            <p className="text-lg font-semibold tabular-nums">{series.certificates_count}</p>
          </div>
        </CardContent>
      </Card>

      <Tabs
        value={tab}
        onValueChange={(value) => onTabChange(value as SeriesDetailTab)}
        className="min-w-0 gap-4"
      >
        <TabsList className="h-10 w-fit max-w-full justify-start overflow-x-auto border border-border/60 bg-muted/60 p-1">
          {SERIES_DETAIL_TABS.map((item) => (
            <TabsTrigger key={item.value} value={item.value}>
              {item.label}
            </TabsTrigger>
          ))}
        </TabsList>

        <TabsContent value="meetings" className="min-w-0">
          <SeriesEventsPanel series={series} />
        </TabsContent>
        <TabsContent value="materials" className="min-w-0">
          <SeriesMaterialsPanel series={series} />
        </TabsContent>
        <TabsContent value="participants" className="min-w-0">
          <SeriesMatrixPanel series={series} />
        </TabsContent>
        <TabsContent value="certificates" className="min-w-0">
          <SeriesAttendancePanel series={series} />
        </TabsContent>
      </Tabs>

      {editOpen ? (
        <SeriesFormDialog open={editOpen} series={series} onClose={() => setEditOpen(false)} />
      ) : null}
    </div>
  )
}
