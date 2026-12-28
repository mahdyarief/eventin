import { useMutation } from '@tanstack/react-query'
import { ImagePlus, Trash2 } from 'lucide-react'
import { useRef, useState, type ReactNode } from 'react'
import { toast } from 'sonner'

import { Button } from '@/components/ui/button'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import type { ManagedEvent } from '@/lib/api/models/admin-event'
import { adminEventQueries } from '@/lib/api/queries/admin-events'

const MAX_BANNER_BYTES = 3 * 1024 * 1024
const ACCEPTED_TYPES = new Set(['image/jpeg', 'image/png', 'image/webp'])

interface EventBannerFieldProps {
  event?: ManagedEvent
  /** Receives the event returned by an upload or removal, so the preview updates without a list refetch. */
  onChange?: (event: ManagedEvent) => void
  /** Shown instead of the upload controls before the event exists on the server. */
  pendingAction?: ReactNode
}

export function EventBannerField({ event, onChange, pendingAction }: EventBannerFieldProps) {
  const inputRef = useRef<HTMLInputElement>(null)
  const [clientError, setClientError] = useState('')
  const upload = useMutation(adminEventQueries.uploadBanner())
  const remove = useMutation(adminEventQueries.deleteBanner())
  const busy = upload.isPending || remove.isPending
  const previewSrc = event?.banner_url || '/mosque.webp'
  const hasCustomBanner = Boolean(event?.banner_url)

  function handleSelect(file?: File) {
    if (!file || !event) return
    if (!ACCEPTED_TYPES.has(file.type)) {
      setClientError('Format gambar harus JPG, PNG, atau WebP.')
      return
    }
    if (file.size > MAX_BANNER_BYTES) {
      setClientError('Ukuran poster atau banner maksimal 3 MB.')
      return
    }
    setClientError('')
    upload.mutate(
      { id: event.id, file },
      {
        onSuccess: (response) => {
          onChange?.(response.data.data)
          toast.success('Poster atau banner diperbarui')
        },
      },
    )
  }

  function handleRemove() {
    if (!event) return
    setClientError('')
    remove.mutate(event.id, {
      onSuccess: (response) => {
        onChange?.(response.data.data)
        toast.success('Banner dikembalikan ke gambar bawaan')
      },
    })
  }

  const errorMessage =
    clientError ||
    (upload.error ? axiosErrorMessage(upload.error) : '') ||
    (remove.error ? axiosErrorMessage(remove.error) : '')

  return (
    <section className="grid gap-3 rounded-xl border bg-muted/15 p-3.5">
      <div className="grid gap-0.5">
        <h3 className="text-sm font-medium">Poster atau banner acara</h3>
        <p className="text-xs text-muted-foreground">
          {hasCustomBanner
            ? 'Banner kustom aktif. JPG, PNG, atau WebP maks. 3 MB.'
            : 'Memakai /mosque.webp jika kosong. Maks. 3 MB.'}
        </p>
      </div>
      <div className="relative aspect-[16/9] w-full overflow-hidden rounded-lg border bg-muted">
        <img src={previewSrc} alt="Pratinjau banner acara" className="size-full object-cover" />
      </div>
      {event ? (
        <div className="flex flex-wrap items-center gap-2">
          <input
            ref={inputRef}
            type="file"
            accept="image/jpeg,image/png,image/webp"
            className="sr-only"
            onChange={(e) => {
              handleSelect(e.target.files?.[0])
              e.target.value = ''
            }}
          />
          <Button
            type="button"
            variant="outline"
            size="sm"
            className="flex-1"
            disabled={busy}
            onClick={() => inputRef.current?.click()}
          >
            <ImagePlus />
            {upload.isPending ? 'Mengunggah…' : 'Unggah gambar'}
          </Button>
          {hasCustomBanner && (
            <Button
              type="button"
              variant="ghost"
              size="sm"
              className="text-destructive hover:text-destructive"
              disabled={busy}
              onClick={handleRemove}
            >
              <Trash2 />
              {remove.isPending ? 'Menghapus…' : 'Hapus'}
            </Button>
          )}
        </div>
      ) : (
        (pendingAction ?? (
          <p className="text-xs text-muted-foreground">
            Simpan acara terlebih dahulu untuk mengunggah poster atau banner.
          </p>
        ))
      )}
      {errorMessage && (
        <p role="alert" className="text-xs text-destructive">
          {errorMessage}
        </p>
      )}
    </section>
  )
}
