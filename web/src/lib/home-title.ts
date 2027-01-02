export const DEFAULT_HOME_TITLE_PREFIX = 'Agenda acara · '
const EMBED_PATH = '/embed/agenda'

type MetaReader = {
  getAttribute: (name: string) => string | null
}

type DocumentLike = {
  location?: { pathname: string } | null
  querySelector: (selector: string) => MetaReader | null
}

let cachedSeoTitle: string | null = null
let cachedFromInitialDocument = false
let inFlightFetch: Promise<string | null> | null = null

function metaContent(doc: DocumentLike, property: string): string | undefined {
  return doc.querySelector(`meta[property="${property}"]`)?.getAttribute('content')?.trim()
}

/** App name the server rendered into the head; every server-rendered page carries it. */
export function extractSiteName(doc: DocumentLike): string | null {
  return metaContent(doc, 'og:site_name') || null
}

/**
 * Extracts the published seo.title from a document titled by the server's homeTitle
 * ("/" and "/embed/agenda"), or "" when the server used its fallback.
 */
export function extractHomeSeoTitle(doc: DocumentLike | null | undefined): string | null {
  if (!doc) return null
  const ogTitle = metaContent(doc, 'og:title')
  if (!ogTitle) return null
  const siteName = extractSiteName(doc)
  const ogUrl = metaContent(doc, 'og:url')
  // Unpromoted pages have no og:url. Except for the embed they are titled with the bare app name.
  const isEmbed = doc.location?.pathname.startsWith(EMBED_PATH) ?? false
  if (!ogUrl && !isEmbed && ogTitle === siteName) return null
  if (ogUrl && !isHomeUrl(ogUrl)) return null
  if (siteName && ogTitle === DEFAULT_HOME_TITLE_PREFIX + siteName) return ''
  return ogTitle
}

function isHomeUrl(url: string): boolean {
  try {
    return new URL(url).pathname === '/'
  } catch {
    return false
  }
}

/** Mirrors the server's homeTitle: published seo.title wins; otherwise follows the app name. */
export function resolveHomeTitle(seoTitle: string | null | undefined, appName: string): string {
  const custom = seoTitle?.trim()
  if (custom) return custom
  return DEFAULT_HOME_TITLE_PREFIX + appName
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

/** Returns the known seo.title from cache or initial SSR head tags when loaded on "/" or the embed. */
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
