import { IconExternalLink } from '@tabler/icons-react'
import { Link } from '@tanstack/react-router'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import type { SeriesMatrixCell, SeriesMatrixColumn, SeriesMatrixRow } from '@/lib/api/models/series'
import { formatEventSchedule } from '@/lib/event-date'

import { formatSeriesDate, MATRIX_STATUS_META } from './series-display'

export interface SelectedMatrixCell {
  row: SeriesMatrixRow
  column: SeriesMatrixColumn
  label: string
  cell: SeriesMatrixCell
}

interface SeriesMatrixCellDialogProps {
  selected: SelectedMatrixCell | null
  onClose: () => void
}

export function SeriesMatrixCellDialog({ selected, onClose }: SeriesMatrixCellDialogProps) {
  if (!selected) return null
  const { row, column, label, cell } = selected
  const meta = MATRIX_STATUS_META[cell.status]

  return (
    <Dialog open={Boolean(selected)} onOpenChange={(next) => !next && onClose()}>
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>
            {label} · {column.title}
          </DialogTitle>
          <DialogDescription>
            {row.name || '-'} · {row.email}
          </DialogDescription>
        </DialogHeader>

        <div className="space-y-3 text-sm">
          <div className="flex items-center justify-between gap-3 rounded-md border px-3 py-2">
            <span className="text-muted-foreground">Status kehadiran</span>
            <Badge variant="outline" className={meta.cellClass}>
              {meta.label}
            </Badge>
          </div>

          <div className="flex items-center justify-between gap-3 rounded-md border px-3 py-2">
            <span className="text-muted-foreground">Jadwal</span>
            <span className="text-right tabular-nums">{formatEventSchedule(column)}</span>
          </div>

          {cell.registration_state ? (
            <div className="flex items-center justify-between gap-3 rounded-md border px-3 py-2">
              <span className="text-muted-foreground">Status registrasi</span>
              <span className="font-medium">{cell.registration_state}</span>
            </div>
          ) : null}

          {cell.check_in_status ? (
            <div className="flex items-center justify-between gap-3 rounded-md border px-3 py-2">
              <span className="text-muted-foreground">Status check-in</span>
              <span className="font-medium">{cell.check_in_status}</span>
            </div>
          ) : null}

          {cell.checked_in_at ? (
            <div className="flex items-center justify-between gap-3 rounded-md border px-3 py-2">
              <span className="text-muted-foreground">Waktu check-in</span>
              <span className="tabular-nums">
                {formatSeriesDate(cell.checked_in_at, column.timezone)}
              </span>
            </div>
          ) : null}

          {cell.reason ? (
            <div className="rounded-md border bg-muted/30 px-3 py-2 text-xs text-muted-foreground">
              Keterangan: {cell.reason}
            </div>
          ) : null}
        </div>

        <DialogFooter>
          <Button variant="outline" onClick={onClose}>
            Tutup
          </Button>
          <Button asChild>
            <Link to="/events/$eventId" params={{ eventId: column.event_id }}>
              <IconExternalLink className="mr-1.5 size-4" />
              Kelola acara
            </Link>
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
