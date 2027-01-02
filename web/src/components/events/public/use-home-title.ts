import { useQuery } from '@tanstack/react-query'
import { useEffect, useState } from 'react'

import { organizerQueries, useOrganizer } from '@/lib/api/queries/organizer'
import {
  extractSiteName,
  getKnownHomeSeoTitle,
  loadHomeSeoTitle,
  resolveHomeTitle,
} from '@/lib/home-title'

import { usePreviewState } from './storefront/use-preview-state'

/** Tab title for "/" and the agenda embed, equal to the one the server rendered. */
export function useHomeTitle(): string {
  const [seoTitle, setSeoTitle] = useState(getKnownHomeSeoTitle)
  const loadedName = useQuery(organizerQueries.detail).data?.app_name
  const fallbackName = useOrganizer().app_name
  const preview = usePreviewState()

  useEffect(() => {
    let active = true
    void loadHomeSeoTitle().then((title) => {
      if (active && title !== null) setSeoTitle(title)
    })
    return () => {
      active = false
    }
  }, [])

  const effectiveSeoTitle = preview.status === 'active' ? (preview.seo.title ?? '') : seoTitle
  // Until the profile loads, the server-rendered name keeps the tab from flashing the default.
  const appName = loadedName ?? extractSiteName(document) ?? fallbackName
  return resolveHomeTitle(effectiveSeoTitle, appName)
}
