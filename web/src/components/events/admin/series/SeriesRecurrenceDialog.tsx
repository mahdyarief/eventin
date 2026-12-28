import { IconAlertTriangle, IconCalendarRepeat, IconCheck } from '@tabler/icons-react'
import { useMutation } from '@tanstack/react-query'
import { useState, type FormEvent } from 'react'
import { toast } from 'sonner'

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
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import type { SeriesRecurrenceFrequency } from '@/lib/api/dtos/series'
import type { EventSeries, SeriesRecurrencePreview } from '@/lib/api/models/series'
import { seriesQueries } from '@/lib/api/queries/series'

import { formatSeriesDate } from './series-display'

interface SeriesRecurrenceDialogProps {
  open: boolean
  series: EventSeries
  onClose: () => void
}

function makeIdempotencyKey() {
  if (typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function') {
    return crypto.randomUUID()
  }
  return `rec-${Date.now()}-${Math.random().toString(36).slice(2, 10)}`
}

export function SeriesRecurrenceDialog({ open, series, onClose }: SeriesRecurrenceDialogProps) {
  const linkedEvents = series.events ?? []
  const [sourceEventId, setSourceEventId] = useState(linkedEvents[0]?.event_id ?? '')
  const [frequency, setFrequency] = useState<SeriesRecurrenceFrequency>('weekly')
  const [intervalText, setIntervalText] = useState('1')
  const [countText, setCountText] = useState('4')
  const [preview, setPreview] = useState<SeriesRecurrencePreview | null>(null)
  const [errorText, setErrorText] = useState('')
  const [idempotencyKey, setIdempotencyKey] = useState(() => makeIdempotencyKey())

  const previewMut = useMutation(seriesQueries.previewRecurrences())
  const commitMut = useMutation(seriesQueries.commitRecurrences())
  const busy = previewMut.isPending || commitMut.isPending

  const hasConflict = Boolean(
    preview?.has_conflicts || preview?.items.some((item) => item.conflict),
  )

  function resetPreview() {
    setPreview(null)
    setErrorText('')
    setIdempotencyKey(makeIdempotencyKey())
  }

  function validateInputs() {
    if (!sourceEventId) {
      setErrorText('Pilih acara sumber yang sudah tertaut.')
      return null
    }
    const interval = Number.parseInt(intervalText, 10)
    if (!Number.isInteger(interval) || interval < 1 || interval > 12) {
      setErrorText('Interval harus bilangan bulat 1 sampai 12.')
      return null
    }
    const count = Number.parseInt(countText, 10)
    if (!Number.isInteger(count) || count < 1 || count > 24) {
      setErrorText('Jumlah pertemuan tambahan harus 1 sampai 24.')
      return null
    }
    return { source_event_id: sourceEventId, frequency, interval, count }
  }

  function handlePreview(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    const payload = validateInputs()
    if (!payload) return
    setErrorText('')
    previewMut.mutate(
      { id: series.id, body: payload },
      {
        onSuccess: (result) => {
          setPreview(result)
          setIdempotencyKey(makeIdempotencyKey())
        },
        onError: (err) => setErrorText(axiosErrorMessage(err)),
      },
    )
  }

  function handleCommit() {
    if (!preview || hasConflict) return
    const payload = validateInputs()
    if (!payload) return
    setErrorText('')
    commitMut.mutate(
      {
        id: series.id,
        body: { ...payload, preview_hash: preview.preview_hash },
        idempotencyKey,
      },
      {
        onSuccess: (result) => {
          toast.success(`${result.created_event_ids.length} draf pertemuan berhasil dibuat.`)
          onClose()
        },
        onError: (err) => setErrorText(axiosErrorMessage(err)),
      },
    )
  }

  return (
    <Dialog
      open={open}
      onOpenChange={(next) => {
        if (!next && !busy) onClose()
      }}
    >
      <DialogContent className="max-h-[90vh] overflow-y-auto sm:max-w-2xl">
        <DialogHeader>
          <DialogTitle className="flex items-center gap-2">
            <IconCalendarRepeat className="size-5 text-teal-700" />
            Buat pertemuan berulang
          </DialogTitle>
          <DialogDescription>
            Salin konfigurasi dari satu acara sumber menjadi draf pertemuan tambahan dalam satu
            transaksi. Peserta, tiket, check-in, materi, dan sertifikat tidak disalin.
          </DialogDescription>
        </DialogHeader>

        <form onSubmit={handlePreview} className="space-y-4">
          <div className="space-y-1.5">
            <Label htmlFor="rec-source">Acara sumber</Label>
            <Select
              value={sourceEventId}
              onValueChange={(value) => {
                setSourceEventId(value)
                resetPreview()
              }}
            >
              <SelectTrigger id="rec-source">
                <SelectValue placeholder="Pilih acara sumber" />
              </SelectTrigger>
              <SelectContent>
                {linkedEvents.map((item, idx) => (
                  <SelectItem key={item.event_id} value={item.event_id}>
                    P{idx + 1} · {item.title}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>

          <div className="grid gap-3 sm:grid-cols-3">
            <div className="space-y-1.5">
              <Label htmlFor="rec-freq">Frekuensi</Label>
              <Select
                value={frequency}
                onValueChange={(value) => {
                  setFrequency(value as SeriesRecurrenceFrequency)
                  resetPreview()
                }}
              >
                <SelectTrigger id="rec-freq">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="weekly">Mingguan</SelectItem>
                  <SelectItem value="monthly">Bulanan</SelectItem>
                </SelectContent>
              </Select>
            </div>
            <div className="space-y-1.5">
              <Label htmlFor="rec-interval">Interval (1–12)</Label>
              <Input
                id="rec-interval"
                type="number"
                min={1}
                max={12}
                value={intervalText}
                onChange={(e) => {
                  setIntervalText(e.target.value)
                  resetPreview()
                }}
              />
            </div>
            <div className="space-y-1.5">
              <Label htmlFor="rec-count">Jumlah draf (1–24)</Label>
              <Input
                id="rec-count"
                type="number"
                min={1}
                max={24}
                value={countText}
                onChange={(e) => {
                  setCountText(e.target.value)
                  resetPreview()
                }}
              />
            </div>
          </div>

          {!preview ? (
            <div className="flex justify-end">
              <Button type="submit" variant="outline" disabled={busy || linkedEvents.length === 0}>
                {previewMut.isPending ? 'Memuat pratinjau...' : 'Tampilkan pratinjau'}
              </Button>
            </div>
          ) : null}
        </form>

        {preview ? (
          <div className="space-y-3 border-t pt-4">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <p className="text-sm font-medium">Pratinjau {preview.items.length} draf baru</p>
              {hasConflict ? (
                <Badge variant="destructive" className="gap-1">
                  <IconAlertTriangle className="size-3.5" />
                  Ada konflik
                </Badge>
              ) : (
                <Badge variant="outline" className="gap-1 text-teal-700 border-teal-300">
                  <IconCheck className="size-3.5" />
                  Siap dibuat
                </Badge>
              )}
            </div>

            <div className="max-h-64 space-y-2 overflow-y-auto pr-1">
              {preview.items.map((item, idx) => (
                <div
                  key={`${item.slug}-${idx}`}
                  className={`rounded-md border px-3 py-2 text-xs ${
                    item.conflict
                      ? 'border-destructive/50 bg-destructive/5'
                      : 'border-border bg-muted/20'
                  }`}
                >
                  <div className="flex flex-wrap items-center justify-between gap-2">
                    <span className="font-medium text-sm text-foreground">
                      P{item.position} · {item.title}
                    </span>
                    <span
                      className={
                        item.conflict
                          ? 'rounded bg-destructive/15 px-1.5 py-0.5 font-semibold text-destructive tabular-nums'
                          : 'text-muted-foreground tabular-nums'
                      }
                    >
                      {formatSeriesDate(item.starts_at, item.timezone)} ({item.timezone})
                    </span>
                  </div>
                  <p className="mt-1 text-muted-foreground">
                    Slug: <code>{item.slug}</code>
                    {item.sessions_count ? ` · ${item.sessions_count} sesi` : ''}
                  </p>
                  {item.conflict ? (
                    <p role="alert" className="mt-1 font-medium text-destructive">
                      {item.conflict_reason || 'Konflik slug atau jadwal pada tanggal ini.'}
                    </p>
                  ) : null}
                </div>
              ))}
            </div>
          </div>
        ) : null}

        {errorText ? (
          <p role="alert" className="text-sm text-destructive">
            {errorText}
          </p>
        ) : null}

        <DialogFooter>
          <Button type="button" variant="outline" disabled={busy} onClick={onClose}>
            Batal
          </Button>
          {preview ? (
            <>
              <Button
                type="button"
                variant="outline"
                disabled={busy}
                onClick={() => resetPreview()}
              >
                Ubah parameter
              </Button>
              <Button
                type="button"
                disabled={busy || hasConflict || preview.items.length === 0}
                onClick={handleCommit}
              >
                {commitMut.isPending ? 'Membuat draf...' : `Buat ${preview.items.length} draf`}
              </Button>
            </>
          ) : null}
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
