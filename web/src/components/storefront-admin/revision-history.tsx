import { useInfiniteQuery, useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { ExternalLink, History, RotateCcw, X } from 'lucide-react'
import { useEffect, useMemo, useRef, useState } from 'react'
import { toast } from 'sonner'

import EmptyState from '@/components/block/common/empty-state'
import { LoadingState } from '@/components/block/common/loading-state'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import type { StorefrontRevision, StorefrontSwatches } from '@/lib/api/models/storefront'
import { storefrontKeys, storefrontQueries } from '@/lib/api/queries/storefront'
import { formatDateTime } from '@/lib/date'
import { setKnownHomeSeoTitle } from '@/lib/home-title'
import {
  buildRollbackPayload,
  canRestoreDefault,
  createRestoreRequest,
  isSafePreviewUrl,
  liveRevisionStatus,
  resolveRollbackError,
  revisionActorLabel,
  revisionRowActions,
  revisionStateBadge,
  swatchesLabel,
  type RestoreRequest,
} from '@/lib/storefront-revision'

import { RestoreDialog } from './restore-dialog'

export function RevisionHistory({ canPublish }: { canPublish: boolean }) {
  const queryClient = useQueryClient()
  const liveQuery = useQuery(storefrontQueries.live)
  const historyQuery = useInfiniteQuery(storefrontQueries.revisions())
  const rollbackMutation = useMutation(storefrontQueries.rollback)
  const previewMutation = useMutation(storefrontQueries.preview)

  const [restoreRequest, setRestoreRequest] = useState<RestoreRequest | null>(null)
  const [restoreError, setRestoreError] = useState<string | null>(null)
  const [conflictMessage, setConflictMessage] = useState<string | null>(null)
  const [previewingNumber, setPreviewingNumber] = useState<number | null>(null)

  const sectionRef = useRef<HTMLDivElement | null>(null)
  const defaultButtonRef = useRef<HTMLButtonElement | null>(null)
  const retryButtonRef = useRef<HTMLButtonElement | null>(null)
  const liveRetryButtonRef = useRef<HTMLButtonElement | null>(null)
  const loadMoreButtonRef = useRef<HTMLButtonElement | null>(null)
  const nextPageRetryButtonRef = useRef<HTMLButtonElement | null>(null)
  const previewButtonRefs = useRef<Map<number, HTMLButtonElement | null>>(new Map())
  const lastTriggerRef = useRef<HTMLButtonElement | null>(null)
  const loadMorePrevCountRef = useRef<number | null>(null)
  const liveRetryPendingRef = useRef(false)

  const revisions = useMemo(
    () => historyQuery.data?.pages.flatMap((page) => page.items) ?? [],
    [historyQuery.data],
  )
  const liveView = liveQuery.data ?? null
  const liveRevision = liveView ? liveView.live_revision : null
  const statusLabel = liveRevisionStatus(liveView)
  const allowDefaultRestore = canRestoreDefault(liveView, canPublish)

  useEffect(() => {
    if (!liveView) return
    setKnownHomeSeoTitle(liveView.config.seo.title ?? '')
  }, [liveView])

  // Move focus back off document.body once "Muat lebih banyak" or next-page retry finishes.
  useEffect(() => {
    if (historyQuery.isFetchingNextPage || loadMorePrevCountRef.current === null) return
    const prevCount = loadMorePrevCountRef.current
    loadMorePrevCountRef.current = null
    if (historyQuery.isFetchNextPageError && nextPageRetryButtonRef.current) {
      nextPageRetryButtonRef.current.focus()
      return
    }
    const firstNew = revisions[prevCount]
    const firstNewButton = firstNew ? previewButtonRefs.current.get(firstNew.number) : null
    if (firstNewButton && !firstNewButton.disabled) {
      firstNewButton.focus()
      return
    }
    if (loadMoreButtonRef.current && !loadMoreButtonRef.current.disabled) {
      loadMoreButtonRef.current.focus()
      return
    }
    sectionRef.current?.focus()
  }, [historyQuery.isFetchingNextPage, historyQuery.isFetchNextPageError, revisions])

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
    if (liveRetryButtonRef.current && !liveRetryButtonRef.current.disabled) {
      liveRetryButtonRef.current.focus()
      return
    }
    sectionRef.current?.focus()
  }

  function openRestore(target: number, trigger: HTMLButtonElement) {
    const request = createRestoreRequest(target, liveRevision)
    if (!request) return
    lastTriggerRef.current = trigger
    setRestoreError(null)
    setConflictMessage(null)
    setRestoreRequest(request)
  }

  function closeRestore() {
    if (rollbackMutation.isPending) return
    setRestoreError(null)
    setRestoreRequest(null)
  }

  function confirmRestore() {
    if (!restoreRequest || rollbackMutation.isPending) return
    const snapshot = restoreRequest
    setRestoreError(null)
    rollbackMutation.mutate(buildRollbackPayload(snapshot), {
      onSuccess: (view) => {
        setKnownHomeSeoTitle(view.config.seo.title ?? '')
        setRestoreRequest(null)
        setConflictMessage(null)
        const label =
          snapshot.revision === 0
            ? 'Tampilan kembali ke bawaan.'
            : `Revisi ${snapshot.revision} dipulihkan sebagai revisi ${view.live_revision}.`
        toast.success(label)
      },
      onError: (error) => {
        const outcome = resolveRollbackError(error, axiosErrorMessage(error))
        if (outcome.shouldCloseDialog) {
          setRestoreRequest(null)
          setRestoreError(null)
          setConflictMessage(outcome.message)
        } else {
          setRestoreError(outcome.message)
        }
        if (outcome.shouldInvalidate) {
          void queryClient.invalidateQueries({ queryKey: storefrontKeys.all })
        }
      },
    })
  }

  function handleLoadNextPage() {
    if (historyQuery.isFetchingNextPage) return
    loadMorePrevCountRef.current = revisions.length
    void historyQuery.fetchNextPage()
  }

  // Move focus back off document.body once retrying live status finishes.
  useEffect(() => {
    if (liveQuery.isFetching || !liveRetryPendingRef.current) return
    liveRetryPendingRef.current = false
    if (liveQuery.isError && liveRetryButtonRef.current) {
      liveRetryButtonRef.current.focus()
      return
    }
    if (defaultButtonRef.current && !defaultButtonRef.current.disabled) {
      defaultButtonRef.current.focus()
      return
    }
    sectionRef.current?.focus()
  }, [liveQuery.isFetching, liveQuery.isError])

  function handleRetryLive() {
    liveRetryPendingRef.current = true
    void liveQuery.refetch()
  }

  function handlePreview(revision: number) {
    if (previewMutation.isPending) return
    // Open synchronously in the click gesture to avoid popup blockers after awaiting the API.
    const tab = window.open('', '_blank')
    if (tab) tab.opener = null
    setPreviewingNumber(revision)
    previewMutation.mutate(revision, {
      onSuccess: ({ url }) => {
        if (!isSafePreviewUrl(url)) {
          tab?.close()
          toast.error('Tautan pratinjau tidak valid.')
          return
        }
        if (!tab) {
          toast.error('Tab pratinjau diblokir browser. Izinkan pop-up untuk situs ini.')
          return
        }
        tab.location.replace(url)
      },
      onError: (error) => {
        tab?.close()
        toast.error(`Gagal membuka pratinjau. ${axiosErrorMessage(error)}`)
      },
      onSettled: () => setPreviewingNumber(null),
    })
  }

  return (
    <div ref={sectionRef} tabIndex={-1} className="grid min-w-0 gap-4 focus:outline-none">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <p className="text-xs text-muted-foreground">{statusLabel ?? ''}</p>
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

      {liveQuery.isError && !liveQuery.data && (
        <div
          role="alert"
          className="grid justify-items-start gap-3 rounded-xl border border-destructive p-4 text-sm text-destructive"
        >
          <p>Gagal memuat status tampilan tayang. {axiosErrorMessage(liveQuery.error)}</p>
          <Button
            ref={liveRetryButtonRef}
            type="button"
            variant="outline"
            size="sm"
            disabled={liveQuery.isFetching}
            onClick={handleRetryLive}
          >
            Coba lagi
          </Button>
        </div>
      )}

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
              restoreReady={liveRevision !== null}
              previewPending={previewingNumber === revision.number}
              anyPreviewPending={previewMutation.isPending}
              previewButtonRef={(el) => {
                if (el) previewButtonRefs.current.set(revision.number, el)
                else previewButtonRefs.current.delete(revision.number)
              }}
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
            ref={nextPageRetryButtonRef}
            type="button"
            variant="outline"
            size="sm"
            disabled={historyQuery.isFetchingNextPage}
            onClick={handleLoadNextPage}
          >
            Coba lagi
          </Button>
        </div>
      )}

      {historyQuery.hasNextPage && !historyQuery.isFetchNextPageError && (
        <Button
          ref={loadMoreButtonRef}
          type="button"
          variant="outline"
          size="sm"
          className="justify-self-center"
          disabled={historyQuery.isFetchingNextPage}
          onClick={handleLoadNextPage}
        >
          {historyQuery.isFetchingNextPage ? 'Memuat…' : 'Muat lebih banyak'}
        </Button>
      )}

      <RestoreDialog
        target={restoreRequest?.revision ?? null}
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
  restoreReady,
  previewPending,
  anyPreviewPending,
  previewButtonRef,
  onPreview,
  onRestore,
}: {
  revision: StorefrontRevision
  canPublish: boolean
  restoreReady: boolean
  previewPending: boolean
  anyPreviewPending: boolean
  previewButtonRef: (el: HTMLButtonElement | null) => void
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
            ref={previewButtonRef}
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
            disabled={!restoreReady}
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
