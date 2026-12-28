import { useMutation, useQuery } from '@tanstack/react-query'
import {
  Download,
  ExternalLink,
  FileText,
  MoreHorizontal,
  Pencil,
  Plus,
  Trash2,
  Upload,
  Video,
} from 'lucide-react'
import { useRef, useState, type FormEvent } from 'react'
import { toast } from 'sonner'

import { downloadBlob } from '@/components/events/admin/download-blob'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import type { ManagedEvent } from '@/lib/api/models/admin-event'
import type { EventMaterial, EventMaterialType } from '@/lib/api/models/material'
import { materialQueries } from '@/lib/api/queries/materials'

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

export function EventMaterialsPanel({ event }: { event: ManagedEvent }) {
  const list = useQuery(materialQueries.adminList(event.id))
  const create = useMutation(materialQueries.create(event.id))
  const update = useMutation(materialQueries.update(event.id))
  const remove = useMutation(materialQueries.remove(event.id))
  const downloadFile = useMutation(materialQueries.downloadAdminFile())
  const fileInputRef = useRef<HTMLInputElement>(null)

  const [editing, setEditing] = useState<EventMaterial | null>(null)
  const [draft, setDraft] = useState<DraftState>(() => emptyDraft(0))
  const [formError, setFormError] = useState('')
  const busy = create.isPending || update.isPending || remove.isPending

  function resetForm() {
    setEditing(null)
    setDraft(emptyDraft(list.data?.length ?? 0))
    setFormError('')
    if (fileInputRef.current) fileInputRef.current.value = ''
  }

  function startEdit(item: EventMaterial) {
    setEditing(item)
    setDraft(draftFromMaterial(item))
    setFormError('')
    if (fileInputRef.current) fileInputRef.current.value = ''
  }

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
      setFormError('File materi harus berformat PDF.')
      return
    }
    if (file.size > MAX_PDF_BYTES) {
      setFormError('Ukuran file PDF maksimal 3 MB.')
      return
    }
    setFormError('')
    setDraft((prev) => ({ ...prev, file, sourceMode: 'file', externalUrl: '' }))
  }

  function handleSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    const title = draft.title.trim()
    if (!title) {
      setFormError('Judul materi wajib diisi.')
      return
    }
    const sortOrder = Number.parseInt(draft.sortOrder, 10)
    if (Number.isNaN(sortOrder) || sortOrder < 0) {
      setFormError('Urutan materi harus berupa angka 0 atau lebih.')
      return
    }
    const useFile = draft.materialType === 'pdf' && draft.sourceMode === 'file'
    const externalUrl = useFile ? '' : draft.externalUrl.trim()
    if (!useFile && !externalUrl.startsWith('https://')) {
      setFormError('Masukkan URL HTTPS yang valid.')
      return
    }
    const keepingExistingFile = Boolean(editing?.has_file && useFile && !draft.file)
    if (useFile && !draft.file && !keepingExistingFile) {
      setFormError('Pilih file PDF untuk diunggah.')
      return
    }
    setFormError('')
    const payload = {
      title,
      description: draft.description.trim(),
      material_type: draft.materialType,
      external_url: externalUrl,
      sort_order: sortOrder,
      file: useFile ? draft.file : null,
    }
    if (editing) {
      update.mutate(
        { eventId: event.id, materialId: editing.id, payload },
        {
          onSuccess: () => {
            toast.success('Materi diperbarui')
            resetForm()
          },
          onError: (err) => setFormError(axiosErrorMessage(err)),
        },
      )
      return
    }
    create.mutate(
      { eventId: event.id, payload },
      {
        onSuccess: () => {
          toast.success('Materi ditambahkan')
          resetForm()
        },
        onError: (err) => setFormError(axiosErrorMessage(err)),
      },
    )
  }

  function handleDelete(item: EventMaterial) {
    remove.mutate(
      { eventId: event.id, materialId: item.id },
      {
        onSuccess: () => {
          toast.success('Materi dihapus')
          if (editing?.id === item.id) resetForm()
        },
        onError: (err) => toast.error(axiosErrorMessage(err)),
      },
    )
  }

  function handleDownload(item: EventMaterial) {
    downloadFile.mutate(
      { eventId: event.id, materialId: item.id },
      {
        onSuccess: (blob) => downloadBlob(blob, item.original_name || 'materi.pdf'),
        onError: (err) => toast.error(axiosErrorMessage(err)),
      },
    )
  }

  return (
    <div className="grid gap-6 p-5">
      <p className="text-sm text-muted-foreground">
        Materi PDF atau rekaman hanya terbuka bagi jamaah yang tiketnya sudah di-check-in.
      </p>

      <form onSubmit={handleSubmit} className="grid gap-4 rounded-xl border p-4">
        <div className="flex items-center justify-between gap-2">
          <h3 className="text-sm font-semibold">{editing ? 'Ubah materi' : 'Tambah materi'}</h3>
          {editing && (
            <Button type="button" variant="ghost" size="sm" onClick={resetForm}>
              Batal ubah
            </Button>
          )}
        </div>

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
              onClick={() => setDraft((prev) => ({ ...prev, sourceMode: 'file', externalUrl: '' }))}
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

        {formError && (
          <p role="alert" className="text-xs text-destructive">
            {formError}
          </p>
        )}

        <Button type="submit" disabled={busy}>
          <Plus />
          {editing ? 'Simpan perubahan' : 'Tambah materi'}
        </Button>
      </form>

      <section className="grid gap-3">
        <h3 className="text-sm font-semibold">Daftar materi ({list.data?.length ?? 0})</h3>
        {list.isPending && <p className="text-sm text-muted-foreground">Memuat materi…</p>}
        {list.error && (
          <p role="alert" className="text-sm text-destructive">
            {axiosErrorMessage(list.error)}
          </p>
        )}
        {!list.isPending && !list.error && list.data?.length === 0 && (
          <p className="rounded-xl border border-dashed p-6 text-center text-sm text-muted-foreground">
            Belum ada materi untuk acara ini.
          </p>
        )}
        {list.data?.map((item) => (
          <article
            key={item.id}
            className="flex flex-wrap items-start justify-between gap-3 rounded-xl border p-4"
          >
            <div className="min-w-0 flex-1 space-y-1">
              <div className="flex items-center gap-2">
                {item.material_type === 'pdf' ? (
                  <FileText className="size-4 shrink-0 text-teal-700" />
                ) : (
                  <Video className="size-4 shrink-0 text-teal-700" />
                )}
                <h4 className="font-medium wrap-anywhere">{item.title}</h4>
              </div>
              {item.description && (
                <p className="text-sm text-muted-foreground wrap-anywhere">{item.description}</p>
              )}
              <p className="text-xs text-muted-foreground">
                {item.has_file
                  ? `PDF lokal: ${item.original_name} (${formatFileSize(item.file_size)})`
                  : item.external_url}
              </p>
            </div>
            <DropdownMenu>
              <DropdownMenuTrigger asChild>
                <Button
                  type="button"
                  variant="ghost"
                  size="sm"
                  className="px-2"
                  aria-label={`Menu aksi untuk ${item.title}`}
                >
                  <MoreHorizontal />
                </Button>
              </DropdownMenuTrigger>
              <DropdownMenuContent align="end" className="w-44">
                <DropdownMenuGroup>
                  {item.has_file ? (
                    <DropdownMenuItem
                      disabled={downloadFile.isPending}
                      onSelect={() => handleDownload(item)}
                    >
                      <Download />
                      Unduh PDF
                    </DropdownMenuItem>
                  ) : (
                    <DropdownMenuItem asChild>
                      <a href={item.external_url} target="_blank" rel="noopener noreferrer">
                        <ExternalLink />
                        Buka tautan
                      </a>
                    </DropdownMenuItem>
                  )}
                  <DropdownMenuItem onSelect={() => startEdit(item)}>
                    <Pencil />
                    Ubah
                  </DropdownMenuItem>
                </DropdownMenuGroup>
                <DropdownMenuSeparator />
                <DropdownMenuGroup>
                  <DropdownMenuItem
                    variant="destructive"
                    disabled={remove.isPending}
                    onSelect={() => handleDelete(item)}
                  >
                    <Trash2 />
                    Hapus
                  </DropdownMenuItem>
                </DropdownMenuGroup>
              </DropdownMenuContent>
            </DropdownMenu>
          </article>
        ))}
      </section>
    </div>
  )
}
