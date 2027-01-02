import { AlertCircle, Eye } from 'lucide-react'
import { useLocation } from '@tanstack/react-router'
import { useEffect } from 'react'

import { Button } from '@/components/ui/button'
import { getBrowserPreviewController, type PreviewState } from '@/lib/storefront-preview'

import { usePreviewState } from './use-preview-state'

function previewBannerMessage(state: PreviewState): string {
  if (state.status === 'invalid') return state.message
  if (state.status !== 'active') return ''
  switch (state.revisionState) {
    case 'live':
      return `Pratinjau revisi ${state.revision}, sedang tayang`
    case 'history':
      return `Pratinjau revisi ${state.revision}, riwayat lama`
    default:
      return `Pratinjau revisi ${state.revision}, belum tayang`
  }
}

export function PreviewBanner() {
  const state = usePreviewState()
  const pathname = useLocation({ select: (location) => location.pathname })

  useEffect(() => {
    const syncPreview = () => {
      void getBrowserPreviewController().sync()
    }
    const syncWhenVisible = () => {
      if (document.visibilityState === 'visible') syncPreview()
    }
    syncPreview()
    window.addEventListener('hashchange', syncPreview)
    document.addEventListener('visibilitychange', syncWhenVisible)
    return () => {
      window.removeEventListener('hashchange', syncPreview)
      document.removeEventListener('visibilitychange', syncWhenVisible)
    }
  }, [pathname])

  if (state.status === 'idle') return null

  const isInvalid = state.status === 'invalid'
  const message = previewBannerMessage(state)
  const toneClass = isInvalid
    ? 'border-destructive/30 bg-destructive-soft text-destructive'
    : 'border-warning/30 bg-warning-soft text-warning'
  const handleDismiss = () => {
    getBrowserPreviewController().dismiss()
  }

  return (
    <div
      role={isInvalid ? 'alert' : 'status'}
      aria-live={isInvalid ? 'assertive' : 'polite'}
      className={'sticky top-0 z-40 border-b ' + toneClass}
    >
      <div className="mx-auto flex max-w-6xl flex-wrap items-center justify-between gap-2 px-5 py-2 md:px-10">
        <p className="inline-flex min-w-0 items-center gap-2 text-sm font-semibold">
          {isInvalid ? (
            <AlertCircle aria-hidden size={16} className="shrink-0" />
          ) : (
            <Eye aria-hidden size={16} className="shrink-0" />
          )}
          <span className="wrap-anywhere">{message}</span>
        </p>
        <Button
          type="button"
          variant="outline"
          size="sm"
          className="min-h-11 shrink-0"
          onClick={handleDismiss}
        >
          Tutup
        </Button>
      </div>
    </div>
  )
}
