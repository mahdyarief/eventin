import { IconArrowDown, IconArrowUp, IconPlus, IconTrash } from '@tabler/icons-react'
import { useMutation, useQuery } from '@tanstack/react-query'
import { MoreHorizontal } from 'lucide-react'
import { useEffect, useMemo, useState } from 'react'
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
import { axiosErrorMessage } from '@/lib/api/axios-error'
import type { EventSeries } from '@/lib/api/models/series'
import { adminEventQueries } from '@/lib/api/queries/admin-events'
import { seriesQueries } from '@/lib/api/queries/series'

interface SeriesEventsPanelProps {
  series: EventSeries
}

export function SeriesEventsPanel({ series }: SeriesEventsPanelProps) {
  const eventsQuery = useQuery(adminEventQueries.list())
  const setEventsMut = useMutation(seriesQueries.setEvents())
  const [selectedIds, setSelectedIds] = useState<string[]>([])

  useEffect(() => {
    setSelectedIds((series.events ?? []).map((item) => item.event_id))
  }, [series.id, series.events])

  const allEvents = useMemo(() => eventsQuery.data ?? [], [eventsQuery.data])
  const eventMap = useMemo(() => new Map(allEvents.map((ev) => [ev.id, ev])), [allEvents])
  const selectedSet = useMemo(() => new Set(selectedIds), [selectedIds])
  const availableEvents = allEvents.filter((ev) => !selectedSet.has(ev.id))

  const move = (index: number, delta: number) => {
    const target = index + delta
    if (target < 0 || target >= selectedIds.length) return
    const next = [...selectedIds]
    const [item] = next.splice(index, 1)
    next.splice(target, 0, item)
    setSelectedIds(next)
  }

  const remove = (id: string) => {
    setSelectedIds((prev) => prev.filter((item) => item !== id))
  }

  const add = (id: string) => {
    setSelectedIds((prev) => (prev.includes(id) ? prev : [...prev, id]))
  }

  const handleSave = () => {
    setEventsMut.mutate(
      { id: series.id, eventIds: selectedIds },
      {
        onSuccess: () => toast.success('Pertemuan seri berhasil diperbarui.'),
        onError: (err) => toast.error(axiosErrorMessage(err)),
      },
    )
  }

  return (
    <Card>
      <CardHeader className="flex flex-col items-start justify-between gap-3 px-5 py-4 sm:flex-row sm:items-center">
        <div className="min-w-0 flex-1 space-y-1">
          <CardTitle className="text-base">Pertemuan terhubung</CardTitle>
          <CardDescription>
            Urutkan acara yang termasuk dalam seri ini. Satu acara hanya dapat tergabung di satu
            seri.
          </CardDescription>
        </div>
        <Button
          size="sm"
          className="shrink-0"
          onClick={handleSave}
          disabled={setEventsMut.isPending}
        >
          {setEventsMut.isPending ? 'Menyimpan...' : 'Simpan urutan'}
        </Button>
      </CardHeader>
      <CardContent className="space-y-4 p-5">
        {selectedIds.length === 0 ? (
          <p className="rounded-md border border-dashed px-4 py-6 text-center text-sm text-muted-foreground">
            Belum ada acara yang dihubungkan ke seri ini.
          </p>
        ) : (
          <div className="space-y-2">
            {selectedIds.map((eventId, idx) => {
              const ev = eventMap.get(eventId)
              const linked = series.events?.find((item) => item.event_id === eventId)
              return (
                <div
                  key={eventId}
                  className="flex items-center justify-between gap-3 rounded-md border px-3 py-2"
                >
                  <div className="min-w-0">
                    <div className="flex items-center gap-2">
                      <Badge variant="outline">#{idx + 1}</Badge>
                      <span className="truncate text-sm font-medium">
                        {ev?.title ?? linked?.title ?? eventId}
                      </span>
                    </div>
                    <p className="mt-0.5 text-xs text-muted-foreground">
                      Status: {ev?.status ?? linked?.status ?? '-'}
                    </p>
                  </div>
                  <DropdownMenu>
                    <DropdownMenuTrigger asChild>
                      <Button
                        size="sm"
                        variant="ghost"
                        className="px-2"
                        aria-label={`Menu aksi untuk ${ev?.title ?? linked?.title ?? eventId}`}
                      >
                        <MoreHorizontal />
                      </Button>
                    </DropdownMenuTrigger>
                    <DropdownMenuContent align="end" className="w-44">
                      <DropdownMenuGroup>
                        <DropdownMenuItem disabled={idx === 0} onSelect={() => move(idx, -1)}>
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
              )
            })}
          </div>
        )}

        <div className="space-y-2 border-t pt-4">
          <p className="text-sm font-medium">Tambahkan acara ke seri</p>
          {availableEvents.length === 0 ? (
            <p className="text-xs text-muted-foreground">Semua acara sudah dipilih.</p>
          ) : (
            <div className="grid gap-2 sm:grid-cols-2">
              {availableEvents.map((ev) => (
                <div
                  key={ev.id}
                  className="flex items-center justify-between gap-2 rounded-md border bg-muted/20 px-3 py-2"
                >
                  <div className="min-w-0">
                    <p className="truncate text-sm font-medium">{ev.title}</p>
                    <p className="text-xs text-muted-foreground">{ev.status}</p>
                  </div>
                  <Button size="sm" variant="outline" onClick={() => add(ev.id)}>
                    <IconPlus className="mr-1 size-3.5" />
                    Tambah
                  </Button>
                </div>
              ))}
            </div>
          )}
        </div>
      </CardContent>
    </Card>
  )
}
