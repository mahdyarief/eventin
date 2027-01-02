import { useInfiniteQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { ExternalLink, History, RotateCcw, X } from 'lucide-react'
import { useRef, useState } from 'react'
import { toast } from 'sonner'

import EmptyState from '@/components/block/common/empty-state'
import { LoadingState } from '@/components/block/common/loading-state'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import type { StorefrontRevision, StorefrontSwatches } from '@/lib/api/models/storefront'
import { storefrontKeys, storefrontQueries } from '@/lib/api/queries/storefront'
import { formatDateTime } from '@/lib/date'
import {
  canRestoreDefault,
  currentLiveRevision,
  isConflictError,
  isSafePreviewUrl,
  revisionActorLabel,
  revisionRowActions,
  revisionStateBadge,
  swatchesLabel,
} from '@/lib/storefront-revision'

import { RestoreDialog } from './restore-dialog'

export function RevisionHistory({ canPublish }: { canPublish: boolean }) {
  const queryClient = useQueryClient()
  const historyQuery = useInfiniteQuery(storefrontQueries.revisions())
  const rollbackMutation = useMutation(storefrontQueries.rollback)
  const previewMutation = useMutation(storefrontQueries.preview)

  const [restoreTarget, setRestoreTarget] = useState<number | null>(null)
  const [restoreError, setRestoreError] = useState<string | null>(null)
  const [conflictMessage, setConflictMessage] = useState<string | null>(null)
  const [previewingNumber, setPreviewingNumber] = useState<number | null>(null)

  const sectionRef = useRef<HTMLDivElement | null>(null)
  const defaultButtonRef = useRef<HTMLButtonElement | null>(null)
  const retryButtonRef = useRef<HTMLButtonElement | null>(null)
  const lastTriggerRef = useRef<HTMLButtonElement | null>(null)

  const revisions = historyQuery.data?.pages.flatMap((page) => page.items) ?? []
  const liveRevision = currentLiveRevision(revisions)
  const allowDefaultRestore = canRestoreDefault(revisions, canPublish)

  function restoreFocus(event: Event) {
    event.preventDefault()
    if (lastTriggerRef.current?.isConnected && !lastTriggerRef.current.disabled) {
      lastTriggerRef.current.focus()
      return
    }
    if (defaultButtonRef.current && !defaultButtonRef.current.disabled) {
      defaultButtonRef.current.focus()
      return
    }
    if (retryButtonRef.current && !retryButtonRef.current.disabled) {
      retryButtonRef.current.focus()
      return
    }
    sectionRef.current?.focus()
  }

  function openRestore(target: number, trigger: HTMLButtonElement) {
    lastTriggerRef.current = trigger
    setRestoreError(null)
    setConflictMessage(null)
    setRestoreTarget(target)
  }

  function closeRestore() {
    if (rollbackMutation.isPending) return
    setRestoreError(null)
    setRestoreTarget(null)
  }

  function confirmRestore() {
    if (restoreTarget === null || rollbackMutation.isPending) return
    const target = restoreTarget
    setRestoreError(null)
    rollbackMutation.mutate(
      { revision: target, expected_live_revision: liveRevision },
      {
        onSuccess: (view) => {
          setRestoreTarget(null)
          setConflictMessage(null)
          const label =
            target === 0
              ? 'Tampilan kembali ke bawaan.'
              : `Revisi ${target} dipulihkan sebagai revisi ${view.live_revision}.`
          toast.success(label)
        },
        onError: (error) => {
          const message = axiosErrorMessage(error)
          if (isConflictError(error)) {
            setRestoreTarget(null)
            setRestoreError(null)
            setConflictMessage(message)
            void queryClient.invalidateQueries({ queryKey: storefrontKeys.all })
            return
          }
          setRestoreError(message)
        },
      },
    )
  }

  function handlePreview(revision: number) {
    if (previewMutation.isPending) return
    setPreviewingNumber(revision)
    previewMutation.mutate(revision, {
      onSuccess: ({ url }) => {
        if (!isSafePreviewUrl(url)) {
          toast.error('Tautan pratinjau tidak valid.')
          return
        }
        window.open(url, '_blank', 'noopener,noreferrer')
      },
      onError: (error) => {
        toast.error(`Gagal membuka pratinjau. ${axiosErrorMessage(error)}`)
      },
      onSettled: () => setPreviewingNumber(null),
    })
  }

  return (
    <div ref={sectionRef} tabIndex={-1} className="grid min-w-0 gap-4 focus:outline-none">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <p className="text-xs text-muted-foreground">
          {liveRevision > 0
            ? `Revisi #${liveRevision} sedang tayang.`
            : 'Tampilan bawaan sedang tayang.'}
        </p>
        {canPublish && (
          <Button
            ref={defaultButtonRef}
            type="button"
            variant="outline"
            size="sm"
            disabled={!allowDefaultRestore || rollbackMutation.isPending}
            onClick={(event) => openRestore(0, event.currentTarget)}
          >
            <RotateCcw aria-hidden />
            Kembali ke tampilan bawaan
          </Button>
        )}
      </div>

      {conflictMessage && (
        <div
          role="alert"
          className="flex items-start justify-between gap-3 rounded-lg border border-destructive bg-destructive-soft p-3 text-sm text-destructive"
        >
          <p className="min-w-0">{conflictMessage}</p>
          <Button
            type="button"
            variant="ghost"
            size="sm"
            aria-label="Tutup peringatan"
            onClick={() => setConflictMessage(null)}
          >
            <X aria-hidden />
          </Button>
        </div>
      )}

      {historyQuery.isPending && <LoadingState label="Memuat riwayat tampilan…" />}

      {historyQuery.isError && !historyQuery.data && (
        <div
          role="alert"
          className="grid justify-items-start gap-3 rounded-xl border border-destructive p-4 text-sm text-destructive"
        >
          <p>Gagal memuat riwayat tampilan. {axiosErrorMessage(historyQuery.error)}</p>
          <Button
            ref={retryButtonRef}
            type="button"
            variant="outline"
            size="sm"
            disabled={historyQuery.isFetching}
            onClick={() => void historyQuery.refetch()}
          >
            Coba lagi
          </Button>
        </div>
      )}

      {historyQuery.isSuccess && revisions.length === 0 && (
        <EmptyState
          framed
          icon={History}
          title="Belum ada riwayat tampilan"
          description="Perubahan tema atau SEO yang disimpan akan tampil di sini."
        />
      )}

      {revisions.length > 0 && (
        <ul className="divide-y rounded-xl border bg-card">
          {revisions.map((revision) => (
            <RevisionRow
              key={revision.number}
              revision={revision}
              canPublish={canPublish}
              previewPending={previewingNumber === revision.number}
              anyPreviewPending={previewMutation.isPending}
              onPreview={handlePreview}
              onRestore={openRestore}
            />
          ))}
        </ul>
      )}

      {historyQuery.isFetchNextPageError && (
        <div
          role="alert"
          className="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-destructive p-3 text-sm text-destructive"
        >
          <p>Gagal memuat halaman berikutnya. {axiosErrorMessage(historyQuery.error)}</p>
          <Button
            type="button"
            variant="outline"
            size="sm"
            disabled={historyQuery.isFetchingNextPage}
            onClick={() => void historyQuery.fetchNextPage()}
          >
            Coba lagi
          </Button>
        </div>
      )}

      {historyQuery.hasNextPage && !historyQuery.isFetchNextPageError && (
        <Button
          type="button"
          variant="outline"
          size="sm"
          className="justify-self-center"
          disabled={historyQuery.isFetchingNextPage}
          onClick={() => void historyQuery.fetchNextPage()}
        >
          {historyQuery.isFetchingNextPage ? 'Memuat…' : 'Muat lebih banyak'}
        </Button>
      )}

      <RestoreDialog
        target={restoreTarget}
        pending={rollbackMutation.isPending}
        error={restoreError}
        onClose={closeRestore}
        onConfirm={confirmRestore}
        onCloseAutoFocus={restoreFocus}
      />
    </div>
  )
}

function RevisionRow({
  revision,
  canPublish,
  previewPending,
  anyPreviewPending,
  onPreview,
  onRestore,
}: {
  revision: StorefrontRevision
  canPublish: boolean
  previewPending: boolean
  anyPreviewPending: boolean
  onPreview: (revision: number) => void
  onRestore: (revision: number, trigger: HTMLButtonElement) => void
}) {
  const badge = revisionStateBadge(revision.state)
  const actions = revisionRowActions(revision, canPublish)
  const noteText = revision.note.trim() || 'Tanpa catatan'

  return (
    <li className="grid gap-3 p-4 sm:grid-cols-[minmax(0,1fr)_auto] sm:items-center sm:gap-4">
      <div className="grid min-w-0 gap-1.5">
        <div className="flex flex-wrap items-center gap-2">
          <span className="font-mono text-sm font-semibold tabular-nums">#{revision.number}</span>
          {badge && (
            <Badge variant={badge.variant} appearance="light" size="sm">
              {badge.label}
            </Badge>
          )}
          <SwatchGroup swatches={revision.swatches} />
        </div>
        <p className="text-sm font-medium wrap-anywhere">{noteText}</p>
        <p className="text-xs text-muted-foreground wrap-anywhere">
          {revisionActorLabel(revision)} ·{' '}
          <span className="tabular-nums">{formatDateTime(revision.created_at)}</span>
        </p>
      </div>
      <div className="flex flex-wrap items-center gap-2 sm:justify-end">
        {actions.canPreview && (
          <Button
            type="button"
            variant="outline"
            size="sm"
            disabled={anyPreviewPending}
            aria-label={`Lihat revisi ${revision.number}`}
            onClick={() => onPreview(revision.number)}
          >
            <ExternalLink aria-hidden />
            {previewPending ? 'Membuka…' : 'Lihat'}
          </Button>
        )}
        {actions.canRestore && (
          <Button
            type="button"
            variant="outline"
            size="sm"
            aria-label={`Pulihkan revisi ${revision.number}`}
            onClick={(event) => onRestore(revision.number, event.currentTarget)}
          >
            <RotateCcw aria-hidden />
            Pulihkan
          </Button>
        )}
      </div>
    </li>
  )
}

function SwatchGroup({ swatches }: { swatches: StorefrontSwatches }) {
  const items = [
    { key: 'background', label: 'Latar', color: swatches.background },
    { key: 'primary', label: 'Utama', color: swatches.primary },
    { key: 'accent', label: 'Aksen', color: swatches.accent },
  ]
  return (
    <span
      role="img"
      aria-label={swatchesLabel(swatches)}
      className="inline-flex items-center gap-1"
    >
      {items.map((item) => (
        <span
          key={item.key}
          title={`${item.label}: ${item.color}`}
          className="inline-block size-4 rounded-sm border border-input"
          style={{ backgroundColor: item.color }}
        />
      ))}
    </span>
  )
}
