import { useMutation } from '@tanstack/react-query'
import { ImagePlus, Trash2 } from 'lucide-react'
import { useRef, useState } from 'react'
import { toast } from 'sonner'

import { Button } from '@/components/ui/button'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import { organizerQueries, type Organizer, type SiteImageKind } from '@/lib/api/queries/organizer'
import { IMAGE_ACCEPT, imageFileError } from '@/lib/image-upload'

const MAX_IMAGE_MIB = 2

export function SiteImagesSection({ current }: { current: Organizer }) {
  return (
    <section className="grid gap-4 rounded-2xl border bg-card p-5 shadow-xs md:p-6">
      <header>
        <h2 className="text-lg font-semibold">Logo dan ikon</h2>
        <p className="mt-1 text-sm text-muted-foreground">
          PNG, JPG, atau WebP, maksimal 2 MB dan 3000 piksel per sisi. Gunakan gambar yang terbaca
          di latar terang. Perubahan langsung tampil ke pengunjung.
        </p>
      </header>
      <div className="grid gap-6 sm:grid-cols-2">
        <SiteImageField
          kind="logo"
          title="Logo"
          hint="Tampil di kepala situs, halaman masuk, dan panel admin. Bila kosong, nama aplikasi yang tampil."
          url={current.logo_url}
        />
        <SiteImageField
          kind="icon"
          title="Ikon situs"
          hint="Tampil di tab browser dan layar utama ponsel setelah halaman dimuat ulang. Bila kosong, diturunkan dari logo."
          url={current.icon_url}
        />
      </div>
    </section>
  )
}

interface SiteImageFieldProps {
  kind: SiteImageKind
  title: string
  hint: string
  url: string
}

function SiteImageField({ kind, title, hint, url }: SiteImageFieldProps) {
  const inputRef = useRef<HTMLInputElement>(null)
  const [clientError, setClientError] = useState('')
  const upload = useMutation(organizerQueries.uploadImage)
  const remove = useMutation(organizerQueries.deleteImage)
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
    const problem = imageFileError(file, MAX_IMAGE_MIB, 'gambar')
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
        {url ? (
          <img
            src={url}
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
          accept={IMAGE_ACCEPT}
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
