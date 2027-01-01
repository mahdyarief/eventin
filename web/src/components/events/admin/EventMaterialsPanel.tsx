import { useMutation, useQuery } from '@tanstack/react-query'
import {
  Download,
  ExternalLink,
  FileText,
  MoreHorizontal,
  Pencil,
  Plus,
  Trash2,
  Video,
} from 'lucide-react'
import { useState } from 'react'
import { toast } from 'sonner'

import EmptyState from '@/components/block/common/empty-state'
import { LoadingState } from '@/components/block/common/loading-state'
import { downloadBlob } from '@/components/events/admin/download-blob'
import {
  EventMaterialFormDialog,
  type MaterialFormPayload,
} from '@/components/events/admin/EventMaterialFormDialog'
import {
  formatFileSize,
  getAccessPolicyMeta,
} from '@/components/events/admin/series/series-display'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import type { ManagedEvent } from '@/lib/api/models/admin-event'
import type { EventMaterial } from '@/lib/api/models/material'
import { materialQueries } from '@/lib/api/queries/materials'

type FormState = { mode: 'add' } | { mode: 'edit'; item: EventMaterial }

export function EventMaterialsPanel({ event }: { event: ManagedEvent }) {
  const list = useQuery(materialQueries.adminList(event.id))
  const create = useMutation(materialQueries.create(event.id))
  const update = useMutation(materialQueries.update(event.id))
  const remove = useMutation(materialQueries.remove(event.id))
  const downloadFile = useMutation(materialQueries.downloadAdminFile())

  const [formState, setFormState] = useState<FormState | null>(null)
  const [formError, setFormError] = useState('')
  const busy = create.isPending || update.isPending

  function closeForm() {
    setFormState(null)
    setFormError('')
  }

  function handleSubmit(payload: MaterialFormPayload) {
    setFormError('')
    if (formState?.mode === 'edit') {
      update.mutate(
        { eventId: event.id, materialId: formState.item.id, payload },
        {
          onSuccess: () => {
            toast.success('Materi diperbarui')
            closeForm()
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
          closeForm()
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
          if (formState?.mode === 'edit' && formState.item.id === item.id) closeForm()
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
    <div className="grid gap-5 p-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <p className="text-sm text-muted-foreground">
          Atur materi PDF atau rekaman. Kebijakan akses bawaan adalah khusus peserta yang hadir.
        </p>
        <Button
          size="sm"
          onClick={() => {
            setFormError('')
            setFormState({ mode: 'add' })
          }}
        >
          <Plus />
          Tambah materi
        </Button>
      </div>

      <section className="grid gap-3">
        <h2 className="text-sm font-semibold">Daftar materi ({list.data?.length ?? 0})</h2>
        {list.isPending && <LoadingState label="Memuat materi…" />}
        {list.error && (
          <p role="alert" className="text-sm text-destructive">
            {axiosErrorMessage(list.error)}
          </p>
        )}
        {!list.isPending && !list.error && list.data?.length === 0 && (
          <EmptyState framed title="Belum ada materi untuk acara ini" />
        )}
        <div className="divide-y">
          {list.data?.map((item) => {
            const policyMeta = getAccessPolicyMeta(item.access_policy)
            return (
              <article
                key={item.id}
                className="flex flex-wrap items-start justify-between gap-3 py-4"
              >
                <div className="min-w-0 flex-1 space-y-1">
                  <div className="flex flex-wrap items-center gap-2">
                    {item.material_type === 'pdf' ? (
                      <FileText className="size-4 shrink-0 text-primary" />
                    ) : (
                      <Video className="size-4 shrink-0 text-primary" />
                    )}
                    <h3 className="font-medium wrap-anywhere">{item.title}</h3>
                    <Badge variant="outline" className={policyMeta.badgeClass}>
                      {policyMeta.shortLabel}
                    </Badge>
                  </div>
                  {item.description && (
                    <p className="text-sm text-muted-foreground wrap-anywhere">
                      {item.description}
                    </p>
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
                      <DropdownMenuItem
                        onSelect={() => {
                          setFormError('')
                          setFormState({ mode: 'edit', item })
                        }}
                      >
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
            )
          })}
        </div>
      </section>

      {formState && (
        <EventMaterialFormDialog
          key={formState.mode === 'edit' ? formState.item.id : 'add'}
          open
          editing={formState.mode === 'edit' ? formState.item : null}
          nextOrder={list.data?.length ?? 0}
          busy={busy}
          errorMessage={formError}
          onClose={closeForm}
          onSubmit={handleSubmit}
        />
      )}
    </div>
  )
}
