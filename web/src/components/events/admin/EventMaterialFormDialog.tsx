import { FileText, Upload, Video } from 'lucide-react'
import { useRef, useState, type FormEvent } from 'react'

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
import { Textarea } from '@/components/ui/textarea'
import type { EventMaterial, EventMaterialType } from '@/lib/api/models/material'

const MAX_PDF_BYTES = 3 * 1024 * 1024

interface DraftState {
  title: string
  description: string
  materialType: EventMaterialType
  sourceMode: 'url' | 'file'
  externalUrl: string
  sortOrder: string
  file: File | null
}

export interface MaterialFormPayload {
  title: string
  description: string
  material_type: EventMaterialType
  external_url: string
  sort_order: number
  file: File | null
}

function emptyDraft(nextOrder: number): DraftState {
  return {
    title: '',
    description: '',
    materialType: 'pdf',
    sourceMode: 'url',
    externalUrl: '',
    sortOrder: String(nextOrder),
    file: null,
  }
}

function draftFromMaterial(item: EventMaterial): DraftState {
  return {
    title: item.title,
    description: item.description,
    materialType: item.material_type,
    sourceMode: item.has_file ? 'file' : 'url',
    externalUrl: item.external_url,
    sortOrder: String(item.sort_order),
    file: null,
  }
}

function formatFileSize(bytes: number) {
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`
}

interface EventMaterialFormDialogProps {
  open: boolean
  editing: EventMaterial | null
  nextOrder: number
  busy: boolean
  errorMessage: string
  onClose: () => void
  onSubmit: (payload: MaterialFormPayload) => void
}

export function EventMaterialFormDialog({
  open,
  editing,
  nextOrder,
  busy,
  errorMessage,
  onClose,
  onSubmit,
}: EventMaterialFormDialogProps) {
  const fileInputRef = useRef<HTMLInputElement>(null)
  const [draft, setDraft] = useState<DraftState>(() =>
    editing ? draftFromMaterial(editing) : emptyDraft(nextOrder),
  )
  const [localError, setLocalError] = useState('')
  const displayedError = localError || errorMessage
  const idleSubmitLabel = editing ? 'Simpan perubahan' : 'Tambah materi'
  const submitLabel = busy ? 'Menyimpan…' : idleSubmitLabel

  function handleTypeChange(nextType: EventMaterialType) {
    setDraft((prev) => ({
      ...prev,
      materialType: nextType,
      sourceMode: nextType === 'recording' ? 'url' : prev.sourceMode,
      file: nextType === 'recording' ? null : prev.file,
    }))
  }

  function handleFileChange(file?: File) {
    if (!file) return
    if (file.type !== 'application/pdf') {
      setLocalError('File materi harus berformat PDF.')
      return
    }
    if (file.size > MAX_PDF_BYTES) {
      setLocalError('Ukuran file PDF maksimal 3 MB.')
      return
    }
    setLocalError('')
    setDraft((prev) => ({ ...prev, file, sourceMode: 'file', externalUrl: '' }))
  }

  function handleSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    const title = draft.title.trim()
    if (!title) {
      setLocalError('Judul materi wajib diisi.')
      return
    }
    const sortOrder = Number.parseInt(draft.sortOrder, 10)
    if (Number.isNaN(sortOrder) || sortOrder < 0) {
      setLocalError('Urutan materi harus berupa angka 0 atau lebih.')
      return
    }
    const useFile = draft.materialType === 'pdf' && draft.sourceMode === 'file'
    const externalUrl = useFile ? '' : draft.externalUrl.trim()
    if (!useFile && !externalUrl.startsWith('https://')) {
      setLocalError('Masukkan URL HTTPS yang valid.')
      return
    }
    const keepingExistingFile = Boolean(editing?.has_file && useFile && !draft.file)
    if (useFile && !draft.file && !keepingExistingFile) {
      setLocalError('Pilih file PDF untuk diunggah.')
      return
    }
    setLocalError('')
    onSubmit({
      title,
      description: draft.description.trim(),
      material_type: draft.materialType,
      external_url: externalUrl,
      sort_order: sortOrder,
      file: useFile ? draft.file : null,
    })
  }

  return (
    <Dialog
      open={open}
      onOpenChange={(next) => {
        if (!next && !busy) onClose()
      }}
    >
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{editing ? 'Ubah materi' : 'Tambah materi'}</DialogTitle>
          <DialogDescription>
            Tambahkan tautan rekaman atau PDF materi untuk peserta yang sudah check-in.
          </DialogDescription>
        </DialogHeader>

        <form onSubmit={handleSubmit} className="grid gap-4">
          <div className="grid gap-2">
            <Label htmlFor="material-title">Judul materi</Label>
            <Input
              id="material-title"
              value={draft.title}
              maxLength={200}
              placeholder="Misalnya: Slide Kajian Fiqih Sesi 1"
              onChange={(e) => setDraft((prev) => ({ ...prev, title: e.target.value }))}
            />
          </div>

          <div className="grid gap-2">
            <Label htmlFor="material-desc">Keterangan (opsional)</Label>
            <Textarea
              id="material-desc"
              value={draft.description}
              maxLength={1000}
              rows={2}
              placeholder="Ringkasan singkat materi atau catatan bagi peserta."
              onChange={(e) => setDraft((prev) => ({ ...prev, description: e.target.value }))}
            />
          </div>

          <div className="grid gap-3 sm:grid-cols-2">
            <div className="grid gap-2">
              <Label>Jenis materi</Label>
              <div className="flex gap-2">
                <Button
                  type="button"
                  size="sm"
                  variant={draft.materialType === 'pdf' ? 'primary' : 'outline'}
                  onClick={() => handleTypeChange('pdf')}
                >
                  <FileText />
                  PDF
                </Button>
                <Button
                  type="button"
                  size="sm"
                  variant={draft.materialType === 'recording' ? 'primary' : 'outline'}
                  onClick={() => handleTypeChange('recording')}
                >
                  <Video />
                  Rekaman
                </Button>
              </div>
            </div>

            <div className="grid gap-2">
              <Label htmlFor="material-order">Urutan</Label>
              <Input
                id="material-order"
                type="number"
                min={0}
                value={draft.sortOrder}
                onChange={(e) => setDraft((prev) => ({ ...prev, sortOrder: e.target.value }))}
              />
            </div>
          </div>

          {draft.materialType === 'pdf' && (
            <div className="flex flex-wrap gap-2">
              <Button
                type="button"
                size="sm"
                variant={draft.sourceMode === 'url' ? 'primary' : 'outline'}
                onClick={() => setDraft((prev) => ({ ...prev, sourceMode: 'url', file: null }))}
              >
                Tautan HTTPS
              </Button>
              <Button
                type="button"
                size="sm"
                variant={draft.sourceMode === 'file' ? 'primary' : 'outline'}
                onClick={() =>
                  setDraft((prev) => ({ ...prev, sourceMode: 'file', externalUrl: '' }))
                }
              >
                <Upload />
                Unggah PDF (maks. 3 MB)
              </Button>
            </div>
          )}

          {draft.sourceMode === 'url' && (
            <div className="grid gap-2">
              <Label htmlFor="material-url">URL HTTPS</Label>
              <Input
                id="material-url"
                type="url"
                placeholder={
                  draft.materialType === 'pdf'
                    ? 'https://example.com/materi.pdf'
                    : 'https://youtube.com/watch?v=...'
                }
                value={draft.externalUrl}
                onChange={(e) => setDraft((prev) => ({ ...prev, externalUrl: e.target.value }))}
              />
            </div>
          )}

          {draft.materialType === 'pdf' && draft.sourceMode === 'file' && (
            <div className="grid gap-2">
              <Label htmlFor="material-file">File PDF</Label>
              <Input
                ref={fileInputRef}
                id="material-file"
                type="file"
                accept="application/pdf,.pdf"
                onChange={(e) => handleFileChange(e.target.files?.[0])}
              />
              {draft.file && (
                <p className="text-xs text-muted-foreground">
                  Dipilih: {draft.file.name} ({formatFileSize(draft.file.size)})
                </p>
              )}
              {!draft.file && editing?.has_file && (
                <p className="text-xs text-muted-foreground">
                  File saat ini: {editing.original_name} ({formatFileSize(editing.file_size)})
                </p>
              )}
            </div>
          )}

          {displayedError && (
            <p role="alert" className="text-xs text-destructive">
              {displayedError}
            </p>
          )}

          <DialogFooter>
            <Button type="button" variant="outline" disabled={busy} onClick={onClose}>
              Batal
            </Button>
            <Button type="submit" disabled={busy}>
              {submitLabel}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}
