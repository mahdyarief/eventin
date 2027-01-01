import {
  Ban,
  Check,
  ChevronDown,
  Clock,
  FileText,
  Play,
  Search,
  TriangleAlert,
  UserX,
  X,
} from 'lucide-react'
import { useQuery } from '@tanstack/react-query'
import { useState } from 'react'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@/components/ui/collapsible'
import { Input } from '@/components/ui/input'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import type { EventSeries, SeriesMatrixCellStatus } from '@/lib/api/models/series'
import { seriesQueries } from '@/lib/api/queries/series'

import { MATRIX_STATUS_META, MATRIX_STATUS_ORDER } from './series-display'
import { SeriesMatrixCellDialog, type SelectedMatrixCell } from './SeriesMatrixCellDialog'

const PAGE_SIZE = 25

function StatusIcon({ status }: { status: SeriesMatrixCellStatus }) {
  switch (status) {
    case 'attended':
      return <Check className="size-3.5 shrink-0" />
    case 'missed':
      return <X className="size-3.5 shrink-0" />
    case 'upcoming':
      return <Clock className="size-3.5 shrink-0" />
    case 'ongoing':
      return <Play className="size-3.5 shrink-0" />
    case 'cancelled_registration':
      return <UserX className="size-3.5 shrink-0" />
    case 'cancelled_event':
      return <Ban className="size-3.5 shrink-0" />
    case 'draft':
      return <FileText className="size-3.5 shrink-0" />
  }
}

interface SeriesMatrixPanelProps {
  series: EventSeries
}

export function SeriesMatrixPanel({ series }: SeriesMatrixPanelProps) {
  const [search, setSearch] = useState('')
  const [eventFilter, setEventFilter] = useState('all')
  const [statusFilter, setStatusFilter] = useState('all')
  const [offset, setOffset] = useState(0)
  const [selectedCell, setSelectedCell] = useState<SelectedMatrixCell | null>(null)

  const matrixQuery = useQuery(
    seriesQueries.matrix(series.id, {
      search: search.trim() || undefined,
      event_id: eventFilter === 'all' ? undefined : eventFilter,
      status: statusFilter === 'all' ? undefined : statusFilter,
      limit: PAGE_SIZE,
      offset,
    }),
  )

  const data = matrixQuery.data
  const columns = data?.columns ?? []
  const rows = data?.rows ?? []
  const total = data?.total ?? 0
  const hasPrev = offset > 0
  const hasNext = offset + PAGE_SIZE < total

  function resetPage() {
    setOffset(0)
  }

  return (
    <Card>
      <CardHeader className="flex flex-col items-start justify-between gap-3 px-5 py-4 lg:flex-row lg:items-center">
        <div className="space-y-1">
          <CardTitle as="h2" className="text-base">
            Matriks kehadiran peserta
          </CardTitle>
          <CardDescription>
            Satu baris per identitas peserta. Klik sel P1…Pn untuk melihat bukti check-in dan tautan
            pengelolaan acara.
          </CardDescription>
        </div>
        <div className="flex w-full flex-wrap items-center gap-2 lg:w-auto">
          <div className="relative min-w-[180px] flex-1 lg:flex-none">
            <Search className="pointer-events-none absolute top-2 left-2.5 size-4 text-muted-foreground" />
            <Input
              className="h-8 pl-8 text-xs"
              placeholder="Cari nama / email…"
              value={search}
              onChange={(e) => {
                setSearch(e.target.value)
                resetPage()
              }}
            />
          </div>
          <Select
            value={eventFilter}
            onValueChange={(value) => {
              setEventFilter(value)
              resetPage()
            }}
          >
            <SelectTrigger className="h-8 w-[140px] text-xs">
              <SelectValue placeholder="Pertemuan" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="all">Semua P</SelectItem>
              {columns.map((col, idx) => (
                <SelectItem key={col.event_id} value={col.event_id}>
                  P{idx + 1} · {col.title}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
          <Select
            value={statusFilter}
            onValueChange={(value) => {
              setStatusFilter(value)
              resetPage()
            }}
          >
            <SelectTrigger className="h-8 w-[140px] text-xs">
              <SelectValue placeholder="Status" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="all">Semua status</SelectItem>
              {MATRIX_STATUS_ORDER.map((status) => (
                <SelectItem key={status} value={status}>
                  {MATRIX_STATUS_META[status].label}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
        </div>
      </CardHeader>

      <CardContent className="space-y-4 p-5">
        <div className="flex flex-wrap gap-2">
          {MATRIX_STATUS_ORDER.map((status) => {
            const meta = MATRIX_STATUS_META[status]
            return (
              <Badge
                key={status}
                variant="outline"
                className={`gap-1 text-[11px] ${meta.cellClass}`}
              >
                <StatusIcon status={status} />
                {meta.label}
              </Badge>
            )
          })}
        </div>

        {matrixQuery.isLoading ? (
          <p className="py-8 text-center text-sm text-muted-foreground">Memuat matriks…</p>
        ) : null}
        {matrixQuery.isError ? (
          <p className="py-8 text-center text-sm text-destructive">
            {axiosErrorMessage(matrixQuery.error)}
          </p>
        ) : null}
        {!matrixQuery.isLoading && !matrixQuery.isError && rows.length === 0 ? (
          <p className="rounded-lg border border-dashed px-4 py-8 text-center text-sm text-muted-foreground">
            Tidak ada data peserta yang cocok dengan filter.
          </p>
        ) : null}

        {!matrixQuery.isLoading && !matrixQuery.isError && rows.length > 0 ? (
          <>
            <div className="hidden overflow-x-auto rounded-lg border border-border md:block">
              <table className="w-full border-collapse text-sm">
                <thead className="bg-muted/50 text-xs text-muted-foreground">
                  <tr className="border-b border-border">
                    <th className="sticky left-0 z-20 min-w-[220px] bg-muted/95 px-3 py-2.5 text-left font-medium backdrop-blur-sm">
                      Peserta
                    </th>
                    <th className="min-w-[92px] px-2.5 py-2.5 text-right font-medium">Hadir</th>
                    {columns.map((col, idx) => (
                      <th
                        key={col.event_id}
                        className="min-w-[92px] px-2 py-2.5 text-center font-medium"
                        title={col.title}
                      >
                        P{idx + 1}
                      </th>
                    ))}
                  </tr>
                </thead>
                <tbody className="divide-y divide-border">
                  {rows.map((row) => (
                    <tr key={row.person_ref} className="hover:bg-muted/20">
                      <td className="sticky left-0 z-10 bg-background px-3 py-2.5 align-middle">
                        <div className="flex items-center gap-1.5">
                          <span className="truncate font-medium">{row.name || '-'}</span>
                          {row.identity_conflict ? (
                            <span title="Konflik identitas duplikat" className="shrink-0">
                              <TriangleAlert
                                role="img"
                                aria-label="Konflik identitas duplikat"
                                className="size-4 text-warning"
                              />
                            </span>
                          ) : null}
                        </div>
                        <p className="truncate text-xs text-muted-foreground">{row.email}</p>
                      </td>
                      <td className="px-2.5 py-2.5 text-right whitespace-nowrap tabular-nums">
                        <span className="font-medium">
                          {row.progress.attended_count}/{row.progress.total_sessions}
                        </span>
                        <p className="text-[11px] text-muted-foreground">
                          {row.progress.attendance_percent === null
                            ? '-'
                            : `${row.progress.attendance_percent}%`}
                        </p>
                      </td>
                      {columns.map((col, idx) => {
                        const cell = row.cells[col.event_id]
                        if (!cell) {
                          return (
                            <td key={col.event_id} className="px-2 py-2.5 text-center text-xs">
                              -
                            </td>
                          )
                        }
                        const meta = MATRIX_STATUS_META[cell.status]
                        return (
                          <td key={col.event_id} className="px-1.5 py-2 text-center">
                            <Button
                              type="button"
                              variant="outline"
                              size="sm"
                              className={`h-7 gap-1 px-2 text-[11px] font-medium ${meta.cellClass}`}
                              onClick={() =>
                                setSelectedCell({ row, column: col, label: `P${idx + 1}`, cell })
                              }
                            >
                              <StatusIcon status={cell.status} />
                              {meta.shortLabel}
                            </Button>
                          </td>
                        )
                      })}
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>

            <div className="space-y-2 md:hidden">
              {rows.map((row) => (
                <Collapsible key={row.person_ref} className="rounded-lg border border-border">
                  <CollapsibleTrigger asChild>
                    <Button
                      variant="ghost"
                      className="flex h-auto w-full items-center justify-between gap-2 px-3 py-2.5 text-left"
                    >
                      <div className="min-w-0 flex-1">
                        <p className="truncate text-sm font-medium">{row.name || '-'}</p>
                        <p className="truncate text-xs text-muted-foreground">{row.email}</p>
                      </div>
                      <div className="flex shrink-0 items-center gap-2">
                        <Badge variant="outline" className="tabular-nums">
                          {row.progress.attended_count}/{row.progress.total_sessions}
                        </Badge>
                        <ChevronDown className="size-4 text-muted-foreground" />
                      </div>
                    </Button>
                  </CollapsibleTrigger>
                  <CollapsibleContent className="space-y-2 border-t px-3 py-2.5">
                    <div className="grid grid-cols-2 gap-2">
                      {columns.map((col, idx) => {
                        const cell = row.cells[col.event_id]
                        if (!cell) return null
                        const meta = MATRIX_STATUS_META[cell.status]
                        return (
                          <Button
                            key={col.event_id}
                            variant="outline"
                            size="sm"
                            className={`h-auto justify-start gap-1.5 px-2.5 py-1.5 text-xs ${meta.cellClass}`}
                            onClick={() =>
                              setSelectedCell({ row, column: col, label: `P${idx + 1}`, cell })
                            }
                          >
                            <StatusIcon status={cell.status} />
                            <span className="font-semibold">P{idx + 1}</span>
                            <span>{meta.shortLabel}</span>
                          </Button>
                        )
                      })}
                    </div>
                  </CollapsibleContent>
                </Collapsible>
              ))}
            </div>

            <div className="flex flex-wrap items-center justify-between gap-2 border-t pt-3 text-xs text-muted-foreground">
              <span className="tabular-nums">
                Menampilkan {offset + 1}–{Math.min(offset + rows.length, total)} dari {total}{' '}
                peserta
              </span>
              <div className="flex items-center gap-2">
                <Button
                  size="sm"
                  variant="outline"
                  disabled={!hasPrev}
                  onClick={() => setOffset((prev) => Math.max(0, prev - PAGE_SIZE))}
                >
                  Sebelumnya
                </Button>
                <Button
                  size="sm"
                  variant="outline"
                  disabled={!hasNext}
                  onClick={() => setOffset((prev) => prev + PAGE_SIZE)}
                >
                  Berikutnya
                </Button>
              </div>
            </div>
          </>
        ) : null}
      </CardContent>

      <SeriesMatrixCellDialog selected={selectedCell} onClose={() => setSelectedCell(null)} />
    </Card>
  )
}
