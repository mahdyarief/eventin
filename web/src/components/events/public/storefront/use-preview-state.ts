import { useSyncExternalStore } from 'react'

import { getBrowserPreviewController, type PreviewState } from '@/lib/storefront-preview'

export function usePreviewState(): PreviewState {
  const controller = getBrowserPreviewController()
  return useSyncExternalStore(controller.subscribe, controller.getSnapshot, controller.getSnapshot)
}
