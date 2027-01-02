import { useMutation } from '@tanstack/react-query'
import { ImagePlus, Trash2 } from 'lucide-react'
import { useRef, useState } from 'react'
import { toast } from 'sonner'

import { Button } from '@/components/ui/button'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import { organizerQueries, type SiteImageKind } from '@/lib/api/queries/organizer'
import { imageFileError, SITE_IMAGE_RULE } from '@/lib/image-upload'

interface SiteImageFieldProps {
  kind: SiteImageKind
  title: string
  hint: string
  url: string
  /** Shown in the preview while nothing is uploaded. */
  fallbackUrl?: string
}

/** Upload, preview and removal of one site image. */
export function SiteImageField({ kind, title, hint, url, fallbackUrl = '' }: SiteImageFieldProps) {
  const inputRef = useRef<HTMLInputElement>(null)
  const [clientError, setClientError] = useState('')
  const upload = useMutation(organizerQueries.uploadImage)
  const remove = useMutation(organizerQueries.deleteImage)
  const preview = url || fallbackUrl
  const busy = upload.isPending || remove.isPending
  const serverError = upload.error ?? remove.error
  const errorMessage = clientError || (serverError ? axiosErrorMessage(serverError) : '')

  function resetErrors() {
    setClientError('')
    upload.reset()
    remove.reset()
  }

  function handleSelect(file?: File) {
    if (!file) return
    resetErrors()
    const problem = imageFileError(file, SITE_IMAGE_RULE)
    if (problem) {
      setClientError(problem)
      return
    }
    upload.mutate({ kind, file }, { onSuccess: () => toast.success(`${title} diperbarui`) })
  }

  function handleRemove() {
    resetErrors()
    remove.mutate(kind, { onSuccess: () => toast.success(`${title} dihapus`) })
  }

  return (
    <div className="grid content-start gap-3">
      <div className="grid gap-0.5">
        <h3 className="text-sm font-medium">{title}</h3>
        <p className="text-xs text-muted-foreground">{hint}</p>
      </div>
      <div className="light-scope flex h-28 items-center justify-center rounded-lg border bg-card p-4 text-sm text-muted-foreground">
        {preview ? (
          <img
            src={preview}
            alt={`${title} saat ini`}
            className="max-h-full max-w-full object-contain"
          />
        ) : (
          'Belum diunggah'
        )}
      </div>
      <div className="flex flex-wrap items-center gap-2">
        <input
          ref={inputRef}
          type="file"
          accept={SITE_IMAGE_RULE.accept}
          aria-label={`Pilih berkas ${title.toLowerCase()}`}
          tabIndex={-1}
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
          disabled={busy}
          onClick={() => inputRef.current?.click()}
        >
          <ImagePlus />
          {upload.isPending ? 'Mengunggah…' : `Unggah ${title.toLowerCase()}`}
        </Button>
        {url && (
          <Button
            type="button"
            variant="ghost"
            size="sm"
            className="text-destructive hover:text-destructive"
            disabled={busy}
            onClick={handleRemove}
          >
            <Trash2 />
            {remove.isPending ? 'Menghapus…' : `Hapus ${title.toLowerCase()}`}
          </Button>
        )}
      </div>
      {errorMessage && (
        <p role="alert" className="text-xs text-destructive">
          {errorMessage}
        </p>
      )}
    </div>
  )
}
