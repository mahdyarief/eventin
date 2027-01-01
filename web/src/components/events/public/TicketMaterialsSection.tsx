import {
  IconDownload,
  IconExternalLink,
  IconFileTypePdf,
  IconLock,
  IconVideo,
} from '@tabler/icons-react'
import { useMutation, useQuery } from '@tanstack/react-query'
import { useState } from 'react'

import { downloadBlob } from '@/components/events/admin/download-blob'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import type { EventMaterial } from '@/lib/api/models/material'
import { materialQueries } from '@/lib/api/queries/materials'

export function TicketMaterialsSection({
  slug,
  token,
  checkedAt,
}: {
  slug: string
  token: string
  checkedAt?: string | null
}) {
  const isCheckedIn = Boolean(checkedAt)
  const list = useQuery(materialQueries.publicList(slug, token, isCheckedIn))
  const download = useMutation(materialQueries.downloadPublicFile(slug, token))
  const [downloadError, setDownloadError] = useState('')

  if (!isCheckedIn) {
    return (
      <section className="rounded-xl border border-border bg-muted/50 p-3.5 text-left text-xs text-muted-foreground">
        <p className="flex items-center gap-2 font-semibold text-foreground">
          <IconLock size={16} aria-hidden />
          Materi kajian
        </p>
        <p className="mt-1">
          Akses PDF dan rekaman terbuka otomatis setelah tiket Anda di-check-in di lokasi.
        </p>
      </section>
    )
  }

  function handleDownload(item: EventMaterial) {
    setDownloadError('')
    download.mutate(item.id, {
      onSuccess: (blob) => downloadBlob(blob, item.original_name || 'materi.pdf'),
      onError: (err) => setDownloadError(axiosErrorMessage(err)),
    })
  }

  if (list.isPending) {
    return (
      <p role="status" className="text-left text-xs text-muted-foreground">
        Memuat materi kajian…
      </p>
    )
  }
  if (list.error) {
    return (
      <p
        role="alert"
        className="rounded-lg bg-destructive-soft p-3 text-left text-xs text-destructive"
      >
        {axiosErrorMessage(list.error)}
      </p>
    )
  }
  if (!list.data || list.data.length === 0) return null

  return (
    <section className="space-y-2.5 rounded-xl border border-border bg-muted/50 p-4 text-left">
      <h3 className="text-sm font-bold text-foreground">Materi kajian</h3>
      <ul className="space-y-2">
        {list.data.map((item) => (
          <li
            key={item.id}
            className="flex items-center justify-between gap-3 rounded-lg border border-border bg-card p-3"
          >
            <div className="min-w-0 flex-1">
              <p className="flex items-center gap-1.5 text-sm font-semibold text-foreground wrap-anywhere">
                {item.material_type === 'pdf' ? (
                  <IconFileTypePdf size={16} className="shrink-0 text-primary" aria-hidden />
                ) : (
                  <IconVideo size={16} className="shrink-0 text-primary" aria-hidden />
                )}
                {item.title}
              </p>
              {item.description && (
                <p className="mt-0.5 text-xs text-muted-foreground wrap-anywhere">
                  {item.description}
                </p>
              )}
            </div>
            {item.has_file ? (
              <button
                type="button"
                disabled={download.isPending}
                onClick={() => handleDownload(item)}
                className="inline-flex shrink-0 cursor-pointer items-center gap-1 rounded-lg bg-primary px-3 py-1.5 text-xs font-semibold text-primary-foreground hover:opacity-95 disabled:opacity-60"
              >
                <IconDownload size={14} aria-hidden />
                PDF
              </button>
            ) : (
              <a
                href={item.external_url}
                target="_blank"
                rel="noopener noreferrer"
                className="inline-flex shrink-0 items-center gap-1 rounded-lg border border-border bg-card px-3 py-1.5 text-xs font-semibold text-foreground hover:bg-muted/50"
              >
                <IconExternalLink size={14} aria-hidden />
                Buka
              </a>
            )}
          </li>
        ))}
      </ul>
      {downloadError && (
        <p role="alert" className="text-xs text-destructive">
          {downloadError}
        </p>
      )}
    </section>
  )
}
