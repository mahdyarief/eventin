import { useMutation } from '@tanstack/react-query'
import { useState } from 'react'
import { toast } from 'sonner'

import {
  AlertDialog,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { useTextForm } from '@/hooks/use-text-form'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import type { ManagedEvent, RecurrenceFrequency } from '@/lib/api/models/admin-event'
import { adminEventQueries } from '@/lib/api/queries/admin-events'

type DuplicateMode = 'single' | 'recurring'
type EndMode = 'count' | 'until'

const zoneOffsets: Record<string, string> = {
  'Asia/Jakarta': '+07:00',
  'Asia/Makassar': '+08:00',
  'Asia/Jayapura': '+09:00',
  UTC: '+00:00',
}

function formatLocalDateTime(iso: string, timezone: string) {
  return new Intl.DateTimeFormat('sv-SE', {
    timeZone: timezone,
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
  })
    .format(new Date(iso))
    .replace(' ', 'T')
}

function toOffsetISO(localValue: string, timezone: string) {
  const offset = zoneOffsets[timezone] ?? '+00:00'
  return new Date(`${localValue}:00${offset}`).toISOString()
}

export function EventDuplicateDialog({
  event,
  onClose,
}: {
  event: ManagedEvent
  onClose: () => void
}) {
  const [mode, setMode] = useState<DuplicateMode>('single')
  const [endMode, setEndMode] = useState<EndMode>('count')
  const [validation, setValidation] = useState('')

  const duplicateMutation = useMutation(adminEventQueries.duplicate())
  const recurrenceMutation = useMutation(adminEventQueries.createRecurrences())
  const pending = duplicateMutation.isPending || recurrenceMutation.isPending
  const error = duplicateMutation.error ?? recurrenceMutation.error

  const singleForm = useTextForm(
    {
      title: `${event.title} (Salinan)`,
      slug: '',
      starts_at: formatLocalDateTime(event.starts_at, event.timezone),
    },
    (values) => {
      const title = values.title.trim()
      const slug = values.slug.trim().toLowerCase()
      const startsAtRaw = values.starts_at.trim()
      setValidation('')
      duplicateMutation.mutate(
        {
          id: event.id,
          body: {
            title: title || undefined,
            slug: slug || undefined,
            starts_at: startsAtRaw ? toOffsetISO(startsAtRaw, event.timezone) : undefined,
          },
        },
        {
          onSuccess: () => {
            toast.success('Acara diduplikasi sebagai draf')
            onClose()
          },
          onError: (err) => toast.error(axiosErrorMessage(err)),
        },
      )
    },
  )

  const recurringForm = useTextForm(
    {
      title: event.title,
      frequency: 'weekly',
      interval: '1',
      count: '4',
      until: '',
    },
    (values) => {
      const interval = Number(values.interval)
      const count = Number(values.count)
      const until = values.until.trim()
      if (endMode === 'count' && (!Number.isInteger(count) || count < 1 || count > 24)) {
        setValidation('Jumlah pertemuan harus antara 1 sampai 24.')
        return
      }
      if (endMode === 'until' && !until) {
        setValidation('Pilih tanggal akhir jadwal berulang.')
        return
      }
      setValidation('')
      recurrenceMutation.mutate(
        {
          id: event.id,
          body: {
            frequency: values.frequency as RecurrenceFrequency,
            interval,
            title: values.title.trim() || undefined,
            count: endMode === 'count' ? count : undefined,
            until: endMode === 'until' ? until : undefined,
          },
        },
        {
          onSuccess: (res) => {
            const total = res.data.data?.length ?? 0
            toast.success(`${total} jadwal berulang dibuat sebagai draf`)
            onClose()
          },
          onError: (err) => toast.error(axiosErrorMessage(err)),
        },
      )
    },
  )

  return (
    <AlertDialog
      open
      onOpenChange={(open) => {
        if (!open && !pending) onClose()
      }}
    >
      <AlertDialogContent className="max-w-lg">
        <AlertDialogHeader>
          <AlertDialogTitle>Duplikasi atau buat jadwal berulang</AlertDialogTitle>
          <AlertDialogDescription>
            Salinan dibuat dengan status <strong>Draf</strong> dan pendaftaran terpisah per tanggal.
            Peserta dan tiket dari &ldquo;{event.title}&rdquo; tidak disalin.
          </AlertDialogDescription>
        </AlertDialogHeader>

        <div className="flex gap-2" role="tablist" aria-label="Mode duplikasi acara">
          <Button
            type="button"
            role="tab"
            size="sm"
            aria-selected={mode === 'single'}
            variant={mode === 'single' ? 'primary' : 'outline'}
            disabled={pending}
            onClick={() => {
              setMode('single')
              setValidation('')
            }}
          >
            Duplikasi sekali
          </Button>
          <Button
            type="button"
            role="tab"
            size="sm"
            aria-selected={mode === 'recurring'}
            variant={mode === 'recurring' ? 'primary' : 'outline'}
            disabled={pending}
            onClick={() => {
              setMode('recurring')
              setValidation('')
            }}
          >
            Jadwal berulang
          </Button>
        </div>

        {mode === 'single' && (
          <form onSubmit={singleForm.onSubmit} className="grid gap-4">
            <div className="grid gap-1.5">
              <Label htmlFor="dup-title">Judul acara baru</Label>
              <Input
                id="dup-title"
                maxLength={250}
                disabled={pending}
                {...singleForm.field('title')}
              />
            </div>
            <div className="grid gap-1.5">
              <Label htmlFor="dup-slug">Alamat halaman (opsional)</Label>
              <Input
                id="dup-slug"
                maxLength={100}
                disabled={pending}
                pattern="[a-z0-9]+(-[a-z0-9]+)*"
                title="Gunakan huruf kecil, angka, dan tanda hubung."
                placeholder="Kosongkan untuk dibuat otomatis"
                {...singleForm.field('slug')}
                onChange={(e) => singleForm.setValue('slug', e.target.value.toLowerCase())}
              />
            </div>
            <div className="grid gap-1.5">
              <Label htmlFor="dup-start">Mulai acara ({event.timezone})</Label>
              <Input
                id="dup-start"
                type="datetime-local"
                disabled={pending}
                {...singleForm.field('starts_at')}
              />
              <span className="text-xs text-muted-foreground">
                Periode buka dan tutup pendaftaran akan digeser mengikuti selisih jadwal baru.
              </span>
            </div>
            {(validation || error) && (
              <p role="alert" className="text-sm text-destructive">
                {validation || axiosErrorMessage(error)}
              </p>
            )}
            <AlertDialogFooter>
              <AlertDialogCancel type="button" disabled={pending} onClick={onClose}>
                Batal
              </AlertDialogCancel>
              <Button type="submit" disabled={pending}>
                {pending ? 'Memproses…' : 'Buat salinan draf'}
              </Button>
            </AlertDialogFooter>
          </form>
        )}

        {mode === 'recurring' && (
          <form onSubmit={recurringForm.onSubmit} className="grid gap-4">
            <div className="grid gap-1.5">
              <Label htmlFor="rec-title">Judul dasar jadwal</Label>
              <Input
                id="rec-title"
                maxLength={250}
                disabled={pending}
                {...recurringForm.field('title')}
              />
            </div>
            <div className="grid gap-4 sm:grid-cols-2">
              <div className="grid gap-1.5">
                <Label htmlFor="rec-frequency">Frekuensi</Label>
                <Select
                  disabled={pending}
                  value={recurringForm.values.frequency}
                  onValueChange={(value) => recurringForm.setValue('frequency', value)}
                >
                  <SelectTrigger id="rec-frequency" size="lg">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="weekly">Mingguan</SelectItem>
                    <SelectItem value="monthly">Bulanan</SelectItem>
                  </SelectContent>
                </Select>
              </div>
              <div className="grid gap-1.5">
                <Label htmlFor="rec-interval">Setiap</Label>
                <Input
                  id="rec-interval"
                  type="number"
                  required
                  min={1}
                  max={12}
                  disabled={pending}
                  {...recurringForm.field('interval')}
                />
              </div>
            </div>
            <div className="grid gap-2">
              <Label>Batas perulangan</Label>
              <div className="flex gap-2">
                <Button
                  type="button"
                  size="sm"
                  variant={endMode === 'count' ? 'primary' : 'outline'}
                  disabled={pending}
                  onClick={() => {
                    setEndMode('count')
                    setValidation('')
                  }}
                >
                  Jumlah pertemuan
                </Button>
                <Button
                  type="button"
                  size="sm"
                  variant={endMode === 'until' ? 'primary' : 'outline'}
                  disabled={pending}
                  onClick={() => {
                    setEndMode('until')
                    setValidation('')
                  }}
                >
                  Tanggal akhir
                </Button>
              </div>
              {endMode === 'count' && (
                <Input
                  aria-label="Jumlah pertemuan"
                  type="number"
                  required
                  min={1}
                  max={24}
                  disabled={pending}
                  {...recurringForm.field('count')}
                />
              )}
              {endMode === 'until' && (
                <Input
                  aria-label="Tanggal akhir"
                  type="date"
                  required
                  disabled={pending}
                  {...recurringForm.field('until')}
                />
              )}
              <span className="text-xs text-muted-foreground">
                Maksimal 24 pertemuan baru per pembuatan. Setiap tanggal memiliki slug dan kuota
                pendaftaran terpisah.
              </span>
            </div>
            {(validation || error) && (
              <p role="alert" className="text-sm text-destructive">
                {validation || axiosErrorMessage(error)}
              </p>
            )}
            <AlertDialogFooter>
              <AlertDialogCancel type="button" disabled={pending} onClick={onClose}>
                Batal
              </AlertDialogCancel>
              <Button type="submit" disabled={pending}>
                {pending ? 'Memproses…' : 'Buat jadwal berulang'}
              </Button>
            </AlertDialogFooter>
          </form>
        )}
      </AlertDialogContent>
    </AlertDialog>
  )
}
