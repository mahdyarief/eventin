export const DEFAULT_HOME_TITLE_PREFIX = 'Agenda acara · '

type MetaReader = {
  getAttribute: (name: string) => string | null
}

type DocumentLike = {
  querySelector: (selector: string) => MetaReader | null
}

let cachedSeoTitle: string | null = null
let cachedFromInitialDocument = false
let inFlightFetch: Promise<string | null> | null = null

/** Extracts the published seo.title from a home document, or "" when server used fallback. */
export function extractHomeSeoTitle(doc: DocumentLike | null | undefined): string | null {
  if (!doc) return null
  const ogUrl = doc.querySelector('meta[property="og:url"]')?.getAttribute('content')
  if (!ogUrl) return null
  try {
    if (new URL(ogUrl).pathname !== '/') return null
  } catch {
    return null
  }
  const ogTitle = doc.querySelector('meta[property="og:title"]')?.getAttribute('content')?.trim()
  if (!ogTitle) return null
  const siteName = doc
    .querySelector('meta[property="og:site_name"]')
    ?.getAttribute('content')
    ?.trim()
  if (siteName && ogTitle === DEFAULT_HOME_TITLE_PREFIX + siteName) return ''
  return ogTitle
}

/** Resolves the home tab title: published seo.title wins; otherwise follows current organizer. */
export function resolveHomeTitle(seoTitle: string | null | undefined, profileName: string): string {
  const custom = seoTitle?.trim()
  if (custom) return custom
  return DEFAULT_HOME_TITLE_PREFIX + profileName
}

/** Updates the cached seo.title after a storefront change in this SPA session. */
export function setKnownHomeSeoTitle(seoTitle: string) {
  cachedSeoTitle = seoTitle.trim()
  cachedFromInitialDocument = true
}

/** Clears cached state (intended for unit tests). */
export function resetHomeSeoTitleCache() {
  cachedSeoTitle = null
  cachedFromInitialDocument = false
  inFlightFetch = null
}

/** Returns the known seo.title from cache or initial SSR head tags when loaded on "/". */
export function getKnownHomeSeoTitle(): string | null {
  if (cachedSeoTitle !== null) return cachedSeoTitle
  if (cachedFromInitialDocument || typeof document === 'undefined') return cachedSeoTitle
  cachedFromInitialDocument = true
  const fromHead = extractHomeSeoTitle(document)
  if (fromHead !== null) cachedSeoTitle = fromHead
  return cachedSeoTitle
}

/** Fetches "/" HTML once to discover seo.title when the user entered on a different route. */
export function loadHomeSeoTitle(): Promise<string | null> {
  const current = getKnownHomeSeoTitle()
  if (current !== null) return Promise.resolve(current)
  if (typeof fetch === 'undefined' || typeof DOMParser === 'undefined') {
    return Promise.resolve(null)
  }
  if (inFlightFetch) return inFlightFetch
  inFlightFetch = fetch('/', {
    headers: { Accept: 'text/html' },
    cache: 'no-store',
    credentials: 'omit',
  })
    .then((response) => (response.ok ? response.text() : ''))
    .then((html) => {
      if (!html) return null
      const doc = new DOMParser().parseFromString(html, 'text/html')
      const parsed = extractHomeSeoTitle(doc)
      if (parsed !== null) cachedSeoTitle = parsed
      return parsed
    })
    .catch(() => null)
    .finally(() => {
      inFlightFetch = null
    })
  return inFlightFetch
}
