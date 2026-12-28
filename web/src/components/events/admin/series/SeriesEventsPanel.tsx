import {
  IconArrowDown,
  IconArrowUp,
  IconCalendarRepeat,
  IconCheck,
  IconExternalLink,
  IconPlus,
  IconRotate2,
  IconTrash,
} from '@tabler/icons-react'
import { useMutation, useQuery } from '@tanstack/react-query'
import { Link } from '@tanstack/react-router'
import { MoreHorizontal } from 'lucide-react'
import { useEffect, useMemo, useState } from 'react'
import { toast } from 'sonner'

import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog'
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
import { axiosErrorMessage } from '@/lib/api/axios-error'
import type { EventSeries, EventSeriesItem } from '@/lib/api/models/series'
import { queries } from '@/lib/api/queries'
import { adminEventQueries } from '@/lib/api/queries/admin-events'
import { seriesQueries } from '@/lib/api/queries/series'

import { formatEventStatus, formatSeriesDate, isStartedNotCompleted } from './series-display'
import { SeriesRecurrenceDialog } from './SeriesRecurrenceDialog'

interface SeriesEventsPanelProps {
  series: EventSeries
}

type PendingConfirm =
  | { kind: 'remove'; eventId: string; title: string; isLast: boolean }
  | { kind: 'reopen'; item: EventSeriesItem }
  | null

function confirmDescription(pendingConfirm: PendingConfirm): string {
  if (!pendingConfirm) return ''
  if (pendingConfirm.kind === 'reopen') {
    return `Status selesai untuk "${pendingConfirm.item.title}" akan dibuka kembali. Status absen peserta pada pertemuan ini berubah menjadi berlangsung.`
  }
  if (pendingConfirm.isLast) {
    return `"${pendingConfirm.title}" adalah acara terakhir di seri ini. Melepasnya membuat jumlah sesi dinilai (Y) menjadi 0.`
  }
  return `Melepas "${pendingConfirm.title}" dapat mengubah jumlah sesi dinilai (Y) dan kelayakan sertifikat.`
}

export function SeriesEventsPanel({ series }: SeriesEventsPanelProps) {
  const profileQuery = useQuery(queries.auth.profile())
  const user = profileQuery.data?.data
  const eventsQuery = useQuery(adminEventQueries.list(user?.id))
  const eventLinksQuery = useQuery(seriesQueries.eventLinks())
  const setEventsMut = useMutation(seriesQueries.setEvents())
  const completionMut = useMutation(seriesQueries.setEventCompletion())
  const [selectedIds, setSelectedIds] = useState<string[]>([])
  const [syncedSeriesId, setSyncedSeriesId] = useState<string | null>(null)
  const [dirty, setDirty] = useState(false)
  const [pendingConfirm, setPendingConfirm] = useState<PendingConfirm>(null)
  const [onlyPendingClose, setOnlyPendingClose] = useState(false)
  const [recurrenceOpen, setRecurrenceOpen] = useState(false)

  const detailLoaded = Array.isArray(series.events)
  const initialIds = useMemo(
    () => (series.events ?? []).map((item) => item.event_id),
    [series.events],
  )

  useEffect(() => {
    if (!detailLoaded) return
    if (syncedSeriesId !== series.id) {
      setSyncedSeriesId(series.id)
      setSelectedIds(initialIds)
      setDirty(false)
      return
    }
    if (!dirty) {
      setSelectedIds(initialIds)
    }
  }, [series.id, detailLoaded, initialIds, syncedSeriesId, dirty])

  const allEvents = useMemo(() => eventsQuery.data ?? [], [eventsQuery.data])
  const eventMap = useMemo(() => new Map(allEvents.map((ev) => [ev.id, ev])), [allEvents])
  const linkedMap = useMemo(
    () => new Map((series.events ?? []).map((item) => [item.event_id, item])),
    [series.events],
  )
  const selectedSet = useMemo(() => new Set(selectedIds), [selectedIds])
  const ownerByEventId = useMemo(() => {
    const map = new Map<string, { seriesId: string; seriesTitle: string }>()
    for (const link of eventLinksQuery.data ?? []) {
      map.set(link.event_id, { seriesId: link.series_id, seriesTitle: link.series_title })
    }
    return map
  }, [eventLinksQuery.data])

  const availableEvents = useMemo(
    () => allEvents.filter((ev) => !selectedSet.has(ev.id) && Boolean(ev.is_series)),
    [allEvents, selectedSet],
  )

  const hasChanges =
    detailLoaded &&
    (selectedIds.length !== initialIds.length ||
      selectedIds.some((id, index) => id !== initialIds[index]))

  const move = (index: number, delta: number) => {
    const target = index + delta
    if (target < 0 || target >= selectedIds.length) return
    const next = [...selectedIds]
    const [item] = next.splice(index, 1)
    next.splice(target, 0, item)
    setDirty(true)
    setSelectedIds(next)
  }

  const remove = (id: string) => {
    const linked = linkedMap.get(id)
    if (linked?.completed_at) {
      toast.error('Pertemuan yang sudah ditandai selesai tidak dapat dilepas.')
      return
    }
    const title = eventMap.get(id)?.title ?? linked?.title ?? 'acara ini'
    setPendingConfirm({
      kind: 'remove',
      eventId: id,
      title,
      isLast: selectedIds.length === 1,
    })
  }

  const add = (id: string) => {
    const owner = ownerByEventId.get(id)
    if (owner && owner.seriesId !== series.id) {
      toast.error(`Acara ini sudah terhubung ke seri "${owner.seriesTitle}".`)
      return
    }
    setDirty(true)
    setSelectedIds((prev) => (prev.includes(id) ? prev : [...prev, id]))
  }

  const handleSave = () => {
    if (!detailLoaded || !hasChanges) return
    setEventsMut.mutate(
      { id: series.id, eventIds: selectedIds, expectedUpdatedAt: series.updated_at },
      {
        onSuccess: () => {
          setDirty(false)
          toast.success('Urutan pertemuan seri berhasil diperbarui.')
        },
        onError: (err) => toast.error(axiosErrorMessage(err)),
      },
    )
  }

  const submitCompletion = (item: EventSeriesItem, completed: boolean) => {
    completionMut.mutate(
      {
        id: series.id,
        eventId: item.event_id,
        body: { completed, expected_updated_at: series.updated_at },
      },
      {
        onSuccess: () =>
          toast.success(
            completed ? 'Pertemuan ditandai selesai.' : 'Status selesai pertemuan dibuka kembali.',
          ),
        onError: (err) => toast.error(axiosErrorMessage(err)),
      },
    )
  }

  const handleToggleCompletion = (item: EventSeriesItem, completed: boolean) => {
    if (!completed) {
      setPendingConfirm({ kind: 'reopen', item })
      return
    }
    submitCompletion(item, true)
  }

  const handleConfirmAction = () => {
    if (!pendingConfirm) return
    const action = pendingConfirm
    setPendingConfirm(null)
    if (action.kind === 'remove') {
      setDirty(true)
      setSelectedIds((prev) => prev.filter((item) => item !== action.eventId))
      return
    }
    submitCompletion(action.item, false)
  }

  const visibleIds = useMemo(() => {
    if (!onlyPendingClose) return selectedIds
    return selectedIds.filter((eventId) => {
      const linked = linkedMap.get(eventId)
      if (!linked) return false
      return isStartedNotCompleted(linked)
    })
  }, [onlyPendingClose, selectedIds, linkedMap])

  const pendingCloseCount = useMemo(
    () => (series.events ?? []).filter((item) => isStartedNotCompleted(item)).length,
    [series.events],
  )

  const pickerLoading = profileQuery.isLoading || eventsQuery.isLoading || eventLinksQuery.isLoading
  const pickerError = profileQuery.isError || eventsQuery.isError || eventLinksQuery.isError

  return (
    <Card className="min-w-0 overflow-hidden">
      <CardHeader className="flex flex-col items-start justify-between gap-3 px-5 py-4 sm:flex-row sm:items-center">
        <div className="min-w-0 flex-1 space-y-1">
          <CardTitle className="text-base">Pertemuan terhubung</CardTitle>
          <CardDescription>
            Urutkan pertemuan (P1…Pn), tandai selesai setelah acara mulai, atau buat draf berulang.
          </CardDescription>
        </div>
        <div className="flex shrink-0 flex-wrap items-center gap-2">
          <Button
            size="sm"
            variant="outline"
            disabled={!detailLoaded || (series.events?.length ?? 0) === 0}
            onClick={() => setRecurrenceOpen(true)}
          >
            <IconCalendarRepeat className="mr-1.5 size-4" />
            Buat berulang
          </Button>
          <Button
            size="sm"
            onClick={handleSave}
            disabled={setEventsMut.isPending || !detailLoaded || !hasChanges}
          >
            {setEventsMut.isPending ? 'Menyimpan...' : 'Simpan urutan'}
          </Button>
        </div>
      </CardHeader>

      <CardContent className="space-y-4 p-5">
        {pendingCloseCount > 0 ? (
          <div className="flex flex-wrap items-center justify-between gap-2 rounded-lg border border-amber-300/70 bg-amber-50/70 px-3 py-2 text-xs dark:border-amber-800 dark:bg-amber-950/30">
            <span className="text-amber-900 dark:text-amber-200 tabular-nums">
              {pendingCloseCount} pertemuan sudah mulai dan belum ditandai selesai.
            </span>
            <Button
              size="sm"
              variant={onlyPendingClose ? 'primary' : 'outline'}
              onClick={() => setOnlyPendingClose((prev) => !prev)}
            >
              {onlyPendingClose ? 'Tampilkan semua' : 'Filter belum selesai'}
            </Button>
          </div>
        ) : null}

        {visibleIds.length === 0 ? (
          <p className="rounded-md border border-dashed px-4 py-6 text-center text-sm text-muted-foreground">
            {onlyPendingClose
              ? 'Tidak ada pertemuan yang sudah mulai dan belum ditandai selesai.'
              : 'Belum ada acara yang dihubungkan ke seri ini.'}
          </p>
        ) : (
          <div className="space-y-2">
            {visibleIds.map((eventId) => {
              const idx = selectedIds.indexOf(eventId)
              const ev = eventMap.get(eventId)
              const linked = linkedMap.get(eventId)
              const isCompleted = Boolean(linked?.completed_at || linked?.status === 'archived')
              const canMarkComplete = Boolean(linked && !isCompleted && linked.status !== 'draft')
              const title = ev?.title ?? linked?.title ?? eventId
              const status = ev?.status ?? linked?.status ?? '-'
              const startsAt = ev?.starts_at ?? linked?.starts_at
              const tz = ev?.timezone ?? linked?.timezone

              return (
                <div
                  key={eventId}
                  className="flex flex-wrap items-center justify-between gap-3 rounded-md border px-3 py-2.5"
                >
                  <div className="min-w-0 flex-1">
                    <div className="flex flex-wrap items-center gap-2">
                      <Badge variant="outline" className="tabular-nums">
                        P{idx + 1}
                      </Badge>
                      <Link
                        to="/events/$eventId"
                        params={{ eventId }}
                        className="truncate text-sm font-medium hover:underline"
                      >
                        {title}
                      </Link>
                      <Badge variant="secondary" className="text-[11px]">
                        {formatEventStatus(status)}
                      </Badge>
                      {isCompleted ? (
                        <Badge className="bg-teal-700 text-[11px] text-white hover:bg-teal-700">
                          Selesai
                        </Badge>
                      ) : null}
                    </div>
                    <p className="mt-1 text-xs text-muted-foreground tabular-nums">
                      {formatSeriesDate(startsAt, tz)}
                    </p>
                  </div>

                  <div className="flex shrink-0 items-center gap-1.5">
                    {canMarkComplete && linked ? (
                      <Button
                        size="sm"
                        variant="outline"
                        disabled={completionMut.isPending}
                        onClick={() => handleToggleCompletion(linked, true)}
                      >
                        <IconCheck className="mr-1 size-3.5" />
                        Tandai selesai
                      </Button>
                    ) : null}

                    <DropdownMenu>
                      <DropdownMenuTrigger asChild>
                        <Button
                          size="sm"
                          variant="ghost"
                          className="px-2"
                          aria-label={`Menu aksi untuk ${title}`}
                        >
                          <MoreHorizontal />
                        </Button>
                      </DropdownMenuTrigger>
                      <DropdownMenuContent align="end" className="w-52">
                        <DropdownMenuGroup>
                          <DropdownMenuItem asChild>
                            <Link to="/events/$eventId" params={{ eventId }}>
                              <IconExternalLink className="size-4" />
                              Buka detail acara
                            </Link>
                          </DropdownMenuItem>
                          {linked?.completed_at ? (
                            <DropdownMenuItem
                              disabled={completionMut.isPending}
                              onSelect={() => handleToggleCompletion(linked, false)}
                            >
                              <IconRotate2 className="size-4" />
                              Buka kembali selesai
                            </DropdownMenuItem>
                          ) : null}
                          <DropdownMenuItem disabled={idx <= 0} onSelect={() => move(idx, -1)}>
                            <IconArrowUp className="size-4" />
                            Naikkan urutan
                          </DropdownMenuItem>
                          <DropdownMenuItem
                            disabled={idx === selectedIds.length - 1}
                            onSelect={() => move(idx, 1)}
                          >
                            <IconArrowDown className="size-4" />
                            Turunkan urutan
                          </DropdownMenuItem>
                        </DropdownMenuGroup>
                        <DropdownMenuSeparator />
                        <DropdownMenuGroup>
                          <DropdownMenuItem variant="destructive" onSelect={() => remove(eventId)}>
                            <IconTrash className="size-4" />
                            Lepas acara
                          </DropdownMenuItem>
                        </DropdownMenuGroup>
                      </DropdownMenuContent>
                    </DropdownMenu>
                  </div>
                </div>
              )
            })}
          </div>
        )}

        <div className="space-y-2 border-t pt-4">
          <p className="text-sm font-medium">Tambahkan acara ke seri</p>
          {pickerLoading ? (
            <p className="text-xs text-muted-foreground">Memuat daftar acara...</p>
          ) : null}
          {!pickerLoading && pickerError ? (
            <p className="text-xs text-destructive">
              Gagal memuat daftar acara atau kepemilikan seri.
            </p>
          ) : null}
          {!pickerLoading && !pickerError && availableEvents.length === 0 ? (
            <p className="text-xs text-muted-foreground">
              Tidak ada acara kajian berseri lain tersedia.
            </p>
          ) : null}
          {!pickerLoading && !pickerError && availableEvents.length > 0 ? (
            <div className="grid min-w-0 gap-2 sm:grid-cols-2">
              {availableEvents.map((ev) => {
                const owner = ownerByEventId.get(ev.id)
                const ownedByOther = Boolean(owner && owner.seriesId !== series.id)
                return (
                  <div
                    key={ev.id}
                    className={`flex items-center justify-between gap-2 rounded-md border px-3 py-2 ${
                      ownedByOther ? 'bg-muted/40 opacity-75' : 'bg-muted/20'
                    }`}
                  >
                    <div className="min-w-0">
                      <p className="truncate text-sm font-medium">{ev.title}</p>
                      <p className="text-xs text-muted-foreground">
                        {formatEventStatus(ev.status)}
                        {ownedByOther ? ` · Milik "${owner?.seriesTitle}"` : ''}
                      </p>
                    </div>
                    <Button
                      size="sm"
                      variant="outline"
                      disabled={ownedByOther}
                      onClick={() => add(ev.id)}
                    >
                      <IconPlus className="mr-1 size-3.5" />
                      {ownedByOther ? 'Terpakai' : 'Tambah'}
                    </Button>
                  </div>
                )
              })}
            </div>
          ) : null}
        </div>
      </CardContent>

      {recurrenceOpen ? (
        <SeriesRecurrenceDialog
          open={recurrenceOpen}
          series={series}
          onClose={() => setRecurrenceOpen(false)}
        />
      ) : null}

      <AlertDialog
        open={pendingConfirm !== null}
        onOpenChange={(open) => {
          if (!open) setPendingConfirm(null)
        }}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>
              {pendingConfirm?.kind === 'reopen'
                ? 'Buka kembali status selesai?'
                : 'Lepas pertemuan dari seri?'}
            </AlertDialogTitle>
            <AlertDialogDescription>{confirmDescription(pendingConfirm)}</AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Batal</AlertDialogCancel>
            <AlertDialogAction
              variant={pendingConfirm?.kind === 'remove' ? 'destructive' : 'primary'}
              onClick={handleConfirmAction}
            >
              {pendingConfirm?.kind === 'reopen' ? 'Buka kembali' : 'Lepas'}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </Card>
  )
}
