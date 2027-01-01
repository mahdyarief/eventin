import { useState, type FormEvent } from 'react'

import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Field, FieldError, FieldLabel } from '@/components/ui/field'
import { Input } from '@/components/ui/input'
import { safeUrlInput } from '@/lib/safe-html'

interface RichTextLinkDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  onSubmit: (url: string) => void
  /** Runs once focus is released, so the editor can take its selection back. */
  onClosed: () => void
}

export function RichTextLinkDialog({
  open,
  onOpenChange,
  onSubmit,
  onClosed,
}: RichTextLinkDialogProps) {
  const [url, setUrl] = useState('')
  const [invalid, setInvalid] = useState(false)

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    // React bubbles submit through the portal into the event form around the editor.
    event.stopPropagation()
    const safe = safeUrlInput(url)
    if (!safe) {
      setInvalid(true)
      return
    }
    onSubmit(safe)
    onOpenChange(false)
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent
        className="sm:max-w-md"
        onCloseAutoFocus={(event) => {
          event.preventDefault()
          setUrl('')
          setInvalid(false)
          onClosed()
        }}
      >
        <form noValidate onSubmit={handleSubmit} className="grid gap-4">
          <DialogHeader>
            <DialogTitle>Tambah tautan</DialogTitle>
            <DialogDescription>Teks yang Anda pilih akan membuka tautan ini.</DialogDescription>
          </DialogHeader>
          <Field data-invalid={invalid}>
            <FieldLabel htmlFor="rich-text-link">Alamat tautan</FieldLabel>
            <Input
              id="rich-text-link"
              variant="lg"
              inputMode="url"
              placeholder="https://contoh.id"
              value={url}
              aria-invalid={invalid}
              onChange={(event) => {
                setUrl(event.target.value)
                setInvalid(false)
              }}
            />
            {invalid && (
              <FieldError>Tautan harus diawali dengan https://, http://, atau mailto:.</FieldError>
            )}
          </Field>
          <DialogFooter>
            <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
              Batal
            </Button>
            <Button type="submit">Tambah tautan</Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}
