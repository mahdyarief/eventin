import { useMutation } from '@tanstack/react-query'
import { useState } from 'react'
import { toast } from 'sonner'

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
import { Switch } from '@/components/ui/switch'
import { Textarea } from '@/components/ui/textarea'
import { useTextForm } from '@/hooks/use-text-form'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import type { EventSeriesFormDto } from '@/lib/api/dtos/series'
import type { EventSeries } from '@/lib/api/models/series'
import { seriesQueries } from '@/lib/api/queries/series'

interface SeriesFormDialogProps {
  open: boolean
  series: EventSeries | null
  onClose: () => void
  onSaved?: (saved: EventSeries) => void
}

export function SeriesFormDialog({ open, series, onClose, onSaved }: SeriesFormDialogProps) {
  const [certEnabled, setCertEnabled] = useState(series?.certificate_enabled ?? true)
  const [isPublic, setIsPublic] = useState(series?.is_public ?? false)
  const [errorText, setErrorText] = useState('')

  const createMut = useMutation(seriesQueries.create())
  const updateMut = useMutation(seriesQueries.update())
  const pending = createMut.isPending || updateMut.isPending

  const form = useTextForm(
    {
      title: series?.title ?? '',
      slug: series?.slug ?? '',
      description: series?.description ?? '',
      certificate_threshold_percent: String(series?.certificate_threshold_percent ?? 75),
      certificate_signer_name: series?.certificate_signer_name ?? '',
      certificate_signer_title: series?.certificate_signer_title ?? '',
      theme_color: series?.theme_color ?? '#0f766e',
    },
    (values) => {
      const title = values.title.trim()
      if (!title) {
        setErrorText('Judul seri kajian wajib diisi.')
        return
      }
      const threshold = Number(values.certificate_threshold_percent)
      if (!Number.isInteger(threshold) || threshold < 1 || threshold > 100) {
        setErrorText('Ambang kehadiran sertifikat harus bilangan bulat 1 sampai 100.')
        return
      }
      setErrorText('')
      const body: EventSeriesFormDto = {
        title,
        slug: values.slug.trim(),
        description: values.description.trim(),
        is_public: isPublic,
        certificate_threshold_percent: threshold,
        certificate_enabled: certEnabled,
        certificate_signer_name: values.certificate_signer_name.trim(),
        certificate_signer_title: values.certificate_signer_title.trim(),
        theme_color: values.theme_color.trim(),
      }
      if (series) {
        updateMut.mutate(
          { id: series.id, body },
          {
            onSuccess: (updated) => {
              toast.success('Seri kajian berhasil diperbarui.')
              onSaved?.(updated)
              onClose()
            },
            onError: (err) => setErrorText(axiosErrorMessage(err)),
          },
        )
        return
      }
      createMut.mutate(body, {
        onSuccess: (created) => {
          toast.success('Seri kajian berhasil dibuat.')
          onSaved?.(created)
          onClose()
        },
        onError: (err) => setErrorText(axiosErrorMessage(err)),
      })
    },
  )

  return (
    <Dialog
      open={open}
      onOpenChange={(next: boolean) => {
        if (!next && !pending) onClose()
      }}
    >
      <DialogContent className="sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>{series ? 'Edit seri kajian' : 'Buat seri kajian'}</DialogTitle>
          <DialogDescription>
            Atur metadata, visibilitas publik, dan ambang kehadiran untuk penerbitan sertifikat.
          </DialogDescription>
        </DialogHeader>

        <form onSubmit={form.onSubmit} className="space-y-4">
          <div className="space-y-1.5">
            <Label htmlFor="series-title">Judul seri</Label>
            <Input
              id="series-title"
              placeholder="Mis. Kajian Tafsir Juz Amma"
              required
              maxLength={250}
              {...form.field('title')}
            />
          </div>

          <div className="grid gap-3 sm:grid-cols-2">
            <div className="space-y-1.5">
              <Label htmlFor="series-slug">Slug (opsional)</Label>
              <Input
                id="series-slug"
                placeholder="otomatis-dari-judul"
                maxLength={80}
                {...form.field('slug')}
              />
            </div>
            <div className="space-y-1.5">
              <Label htmlFor="series-threshold">Ambang kehadiran (%)</Label>
              <Input
                id="series-threshold"
                type="number"
                min={1}
                max={100}
                required
                {...form.field('certificate_threshold_percent')}
              />
            </div>
          </div>

          <div className="space-y-1.5">
            <Label htmlFor="series-desc">Deskripsi</Label>
            <Textarea
              id="series-desc"
              rows={2}
              maxLength={1000}
              placeholder="Ringkasan materi atau jadwal seri kajian"
              {...form.field('description')}
            />
          </div>

          <div className="flex items-center justify-between rounded-md border px-3 py-2.5">
            <div>
              <p className="text-sm font-medium">Tampilkan di halaman publik</p>
              <p className="text-xs text-muted-foreground">
                Seri yang diterbitkan dapat diakses di /s/{series?.slug || 'slug-seri'}.
              </p>
            </div>
            <Switch checked={isPublic} onCheckedChange={setIsPublic} />
          </div>

          <div className="flex items-center justify-between rounded-md border px-3 py-2.5">
            <div>
              <p className="text-sm font-medium">Aktifkan penerbitan sertifikat</p>
              <p className="text-xs text-muted-foreground">
                Peserta yang memenuhi ambang kehadiran dapat memperoleh sertifikat PDF.
              </p>
            </div>
            <Switch checked={certEnabled} onCheckedChange={setCertEnabled} />
          </div>

          <div className="grid gap-3 sm:grid-cols-2">
            <div className="space-y-1.5">
              <Label htmlFor="series-signer-name">Penanda tangan</Label>
              <Input
                id="series-signer-name"
                placeholder="Nama ustaz / ketua"
                maxLength={150}
                {...form.field('certificate_signer_name')}
              />
            </div>
            <div className="space-y-1.5">
              <Label htmlFor="series-signer-title">Jabatan</Label>
              <Input
                id="series-signer-title"
                placeholder="Mis. Ketua Panitia"
                maxLength={150}
                {...form.field('certificate_signer_title')}
              />
            </div>
          </div>

          <div className="space-y-1.5">
            <Label htmlFor="series-color">Warna aksen sertifikat</Label>
            <Input
              id="series-color"
              placeholder="#0f766e"
              maxLength={20}
              {...form.field('theme_color')}
            />
          </div>

          {errorText ? <p className="text-sm text-destructive">{errorText}</p> : null}

          <DialogFooter>
            <Button type="button" variant="outline" disabled={pending} onClick={onClose}>
              Batal
            </Button>
            <Button type="submit" disabled={pending}>
              {pending ? 'Menyimpan...' : 'Simpan'}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}
