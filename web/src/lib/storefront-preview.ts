export const PREVIEW_HASH_PREFIX = '#preview='
export const PREVIEW_STORAGE_KEY = 'eventin.storefront.preview.token'
export const PREVIEW_STYLE_ID = 'storefront-preview'
export const PREVIEW_INVALID_MESSAGE = 'Tautan pratinjau tidak berlaku lagi.'
export const PREVIEW_TRANSIENT_MESSAGE =
  'Pratinjau gagal dimuat sementara. Muat ulang halaman untuk mencoba lagi.'
export const PREVIEW_RATE_LIMIT_MESSAGE =
  'Terlalu banyak permintaan pratinjau. Tunggu sebentar, lalu muat ulang halaman.'

export type StorefrontPreviewState = 'draft' | 'live' | 'history'

export interface StorefrontPreviewSEO {
  title?: string
  description?: string
}

export interface StorefrontPreviewData {
  revision: number
  state: StorefrontPreviewState
  css: string
  seo: StorefrontPreviewSEO
}

export type PreviewState =
  | { status: 'idle' }
  | {
      status: 'active'
      revision: number
      revisionState: StorefrontPreviewState
      css: string
      seo: StorefrontPreviewSEO
    }
  | { status: 'invalid'; message: string }

export interface StorageLike {
  getItem: (key: string) => string | null
  setItem: (key: string, value: string) => void
  removeItem: (key: string) => void
}

export interface HistoryLike {
  replaceState: (data: unknown, unused: string, url?: string | URL | null) => void
}

export interface LocationLike {
  hash: string
  pathname: string
  search: string
}

export interface StyleElementLike {
  id: string
  textContent: string | null
  remove: () => void
}

export interface PreviewDocumentLike {
  title: string
  head: { appendChild: (el: StyleElementLike) => unknown }
  getElementById: (id: string) => StyleElementLike | null
  createElement: (tag: 'style') => StyleElementLike
}

export interface PreviewControllerDeps {
  location: LocationLike
  history: HistoryLike
  storage: StorageLike
  document: PreviewDocumentLike
  resolve: (token: string) => Promise<StorefrontPreviewData>
}

export interface PreviewController {
  getSnapshot: () => PreviewState
  sync: () => Promise<PreviewState>
  dismiss: () => PreviewState
}

export function extractPreviewToken(hash: string): { found: boolean; token: string | null } {
  if (!hash.startsWith(PREVIEW_HASH_PREFIX)) {
    return { found: false, token: null }
  }
  const raw = hash.slice(PREVIEW_HASH_PREFIX.length)
  try {
    const decoded = decodeURIComponent(raw)
    return { found: true, token: decoded.trim() === '' ? '' : decoded }
  } catch {
    return { found: true, token: '' }
  }
}

export function consumePreviewToken(
  location: LocationLike,
  history: HistoryLike,
  storage: StorageLike,
): { token: string | null; fromFragment: boolean } {
  const extracted = extractPreviewToken(location.hash)
  if (!extracted.found) {
    const stored = safeGetItem(storage, PREVIEW_STORAGE_KEY)
    return { token: stored && stored.length > 0 ? stored : null, fromFragment: false }
  }
  history.replaceState(null, '', location.pathname + location.search)
  if (!extracted.token) {
    safeRemoveItem(storage, PREVIEW_STORAGE_KEY)
    return { token: '', fromFragment: true }
  }
  safeSetItem(storage, PREVIEW_STORAGE_KEY, extracted.token)
  return { token: extracted.token, fromFragment: true }
}

export function applyPreviewStyle(doc: PreviewDocumentLike, css: string): StyleElementLike | null {
  const existing = doc.getElementById(PREVIEW_STYLE_ID)
  if (css === '') {
    existing?.remove()
    return null
  }
  const style = existing ?? doc.createElement('style')
  style.id = PREVIEW_STYLE_ID
  style.textContent = css
  doc.head.appendChild(style)
  return style
}

export function removePreviewStyle(doc: PreviewDocumentLike): void {
  doc.getElementById(PREVIEW_STYLE_ID)?.remove()
}

export function clearPreview(
  storage: StorageLike,
  doc: PreviewDocumentLike,
  previousTitle: string | null,
): void {
  safeRemoveItem(storage, PREVIEW_STORAGE_KEY)
  removePreviewStyle(doc)
  if (previousTitle !== null) {
    doc.title = previousTitle
  }
}

interface PreviewErrorClassification {
  permanent: boolean
  message: string
}

export function classifyPreviewError(err: unknown): PreviewErrorClassification {
  const response =
    typeof err === 'object' && err !== null
      ? (err as { response?: { status?: unknown; data?: { message?: unknown } } }).response
      : undefined
  const status = typeof response?.status === 'number' ? response.status : undefined
  const serverMessage =
    typeof response?.data?.message === 'string' && response.data.message.trim() !== ''
      ? response.data.message
      : undefined

  if (status === 429) {
    return { permanent: false, message: PREVIEW_RATE_LIMIT_MESSAGE }
  }
  if (status === undefined || status >= 500) {
    return { permanent: false, message: PREVIEW_TRANSIENT_MESSAGE }
  }
  return { permanent: true, message: serverMessage ?? PREVIEW_INVALID_MESSAGE }
}

function isPreviewRevisionState(value: unknown): value is StorefrontPreviewState {
  return value === 'draft' || value === 'live' || value === 'history'
}

function isValidPreviewPayload(value: unknown): value is StorefrontPreviewData {
  if (typeof value !== 'object' || value === null) return false
  const candidate = value as Record<string, unknown>
  if (typeof candidate.revision !== 'number' || typeof candidate.css !== 'string') return false
  if (!isPreviewRevisionState(candidate.state)) return false
  if (
    candidate.seo !== undefined &&
    (typeof candidate.seo !== 'object' || candidate.seo === null)
  ) {
    return false
  }
  return true
}

// Home SEO title mirrors server/internal/web/meta.go: only "/" uses storefront SEO title.
function applyPreviewTitle(
  doc: PreviewDocumentLike,
  pathname: string,
  title: string | undefined,
  previousTitle: string | null,
): string | null {
  if (pathname === '/' && title && title.trim() !== '') {
    const saved = previousTitle ?? doc.title
    doc.title = title
    return saved
  }
  if (previousTitle !== null) {
    doc.title = previousTitle
  }
  return null
}

function safeGetItem(storage: StorageLike, key: string): string | null {
  try {
    return storage.getItem(key)
  } catch {
    return null
  }
}

function safeSetItem(storage: StorageLike, key: string, value: string): void {
  try {
    storage.setItem(key, value)
  } catch {
    // Storage may be unavailable in restricted browsing contexts.
  }
}

function safeRemoveItem(storage: StorageLike, key: string): void {
  try {
    storage.removeItem(key)
  } catch {
    // Ignore storage removal errors so UI cleanup still completes.
  }
}

export function createPreviewController(deps: PreviewControllerDeps): PreviewController {
  let state: PreviewState = { status: 'idle' }
  let cache: { token: string; data: StorefrontPreviewData } | null = null
  let previousTitle: string | null = null
  let inFlight: { token: string; promise: Promise<PreviewState> } | null = null
  let generation = 0

  const applyActive = (token: string, data: StorefrontPreviewData): PreviewState => {
    const seo = data.seo ?? {}
    applyPreviewStyle(deps.document, data.css)
    previousTitle = applyPreviewTitle(
      deps.document,
      deps.location.pathname,
      seo.title,
      previousTitle,
    )
    cache = { token, data: { revision: data.revision, state: data.state, css: data.css, seo } }
    state = {
      status: 'active',
      revision: data.revision,
      revisionState: data.state,
      css: data.css,
      seo,
    }
    return state
  }

  const invalidate = (message: string, removeToken: boolean): PreviewState => {
    if (removeToken) {
      clearPreview(deps.storage, deps.document, previousTitle)
      cache = null
      previousTitle = null
      state = { status: 'invalid', message }
      return state
    }
    removePreviewStyle(deps.document)
    if (previousTitle !== null) deps.document.title = previousTitle
    cache = null
    previousTitle = null
    state = { status: 'invalid', message }
    return state
  }

  const resetIdle = (): PreviewState => {
    if (cache === null) return state
    clearPreview(deps.storage, deps.document, previousTitle)
    cache = null
    previousTitle = null
    state = { status: 'idle' }
    return state
  }

  const sync = async (): Promise<PreviewState> => {
    const { token, fromFragment } = consumePreviewToken(deps.location, deps.history, deps.storage)
    if (fromFragment && !token) {
      generation += 1
      inFlight = null
      return invalidate(PREVIEW_INVALID_MESSAGE, true)
    }
    if (!token) {
      return resetIdle()
    }
    if (!fromFragment && cache !== null && cache.token === token) {
      return applyActive(token, cache.data)
    }
    if (!fromFragment && inFlight !== null && inFlight.token === token) {
      return inFlight.promise
    }

    const requestGen = ++generation
    const promise = deps
      .resolve(token)
      .then((data) => {
        if (requestGen !== generation) return state
        if (!isValidPreviewPayload(data)) {
          return invalidate(PREVIEW_INVALID_MESSAGE, true)
        }
        return applyActive(token, data)
      })
      .catch((err: unknown) => {
        if (requestGen !== generation) return state
        const classified = classifyPreviewError(err)
        return invalidate(classified.message, classified.permanent)
      })
      .finally(() => {
        if (inFlight?.promise === promise) {
          inFlight = null
        }
      })

    inFlight = { token, promise }
    return promise
  }

  const dismiss = (): PreviewState => {
    generation += 1
    inFlight = null
    clearPreview(deps.storage, deps.document, previousTitle)
    cache = null
    previousTitle = null
    state = { status: 'idle' }
    return state
  }

  return {
    getSnapshot: () => state,
    sync,
    dismiss,
  }
}

let browserController: PreviewController | null = null

export function getBrowserPreviewController(): PreviewController {
  if (browserController !== null) return browserController
  browserController = createPreviewController({
    location: window.location,
    history: window.history,
    storage: window.sessionStorage,
    document: window.document as unknown as PreviewDocumentLike,
    resolve: async (token) => {
      const { storefrontPreviewService } = await import('./api/services/storefront-preview')
      const res = await storefrontPreviewService.resolve(token)
      return res.data.data
    },
  })
  return browserController
}
