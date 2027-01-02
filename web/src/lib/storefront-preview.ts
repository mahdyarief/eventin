export const PREVIEW_HASH_PREFIX = '#preview='
export const PREVIEW_STORAGE_KEY = 'eventin.storefront.preview.token'
export const PREVIEW_STYLE_ID = 'storefront-preview'
export const PREVIEW_INVALID_MESSAGE = 'Tautan pratinjau tidak berlaku lagi.'
export const PREVIEW_TRANSIENT_MESSAGE =
  'Pratinjau gagal dimuat sementara. Muat ulang halaman untuk mencoba lagi.'
export const PREVIEW_RATE_LIMIT_MESSAGE =
  'Terlalu banyak permintaan pratinjau. Tunggu sebentar, lalu muat ulang halaman.'

const PREVIEW_TOKEN_PAYLOAD_BYTES = 20
const MAX_TIMEOUT_MS = 0x7fffffff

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
  now?: () => number
  setTimer?: (fn: () => void, ms: number) => ReturnType<typeof setTimeout>
  clearTimer?: (handle: ReturnType<typeof setTimeout>) => void
}

export interface PreviewController {
  getSnapshot: () => PreviewState
  subscribe: (listener: () => void) => () => void
  sync: () => Promise<PreviewState>
  dismiss: () => PreviewState
}

function decodeBase64Url(input: string): Uint8Array | null {
  if (!/^[A-Za-z0-9\-_]+$/.test(input)) return null
  const normalized = input.replace(/-/g, '+').replace(/_/g, '/')
  const padded = normalized.padEnd(normalized.length + ((4 - (normalized.length % 4)) % 4), '=')
  try {
    const binary = atob(padded)
    const bytes = new Uint8Array(binary.length)
    for (let i = 0; i < binary.length; i += 1) {
      bytes[i] = binary.charCodeAt(i)
    }
    return bytes
  } catch {
    return null
  }
}

/**
 * Reads the advisory expiry timestamp embedded in a preview token payload
 * solely to purge expired tokens from sessionStorage client-side. The server
 * remains the sole authority for signature and expiry verification.
 */
export function parsePreviewTokenExpiryMs(token: string): number | null {
  const parts = token.split('.')
  if (parts.length !== 2) return null
  const payload = decodeBase64Url(parts[0])
  if (!payload || payload.length !== PREVIEW_TOKEN_PAYLOAD_BYTES) return null
  const view = new DataView(payload.buffer, payload.byteOffset, payload.byteLength)
  const unixSec = view.getBigInt64(8, false)
  const unixNsec = view.getUint32(16, false)
  if (unixNsec >= 1_000_000_000) return null
  return Number(unixSec) * 1000 + Math.floor(unixNsec / 1_000_000)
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

function isTokenExpired(token: string, nowMs: number): boolean {
  const exp = parsePreviewTokenExpiryMs(token)
  return exp !== null && exp <= nowMs
}

export function consumePreviewToken(
  location: LocationLike,
  history: HistoryLike,
  storage: StorageLike,
  nowMs: number = Date.now(),
): { token: string | null; fromFragment: boolean } {
  const extracted = extractPreviewToken(location.hash)
  if (!extracted.found) {
    return readStoredPreviewToken(storage, nowMs)
  }
  history.replaceState(null, '', location.pathname + location.search)
  if (!extracted.token || isTokenExpired(extracted.token, nowMs)) {
    safeRemoveItem(storage, PREVIEW_STORAGE_KEY)
    return { token: '', fromFragment: true }
  }
  safeSetItem(storage, PREVIEW_STORAGE_KEY, extracted.token)
  return { token: extracted.token, fromFragment: true }
}

function readStoredPreviewToken(
  storage: StorageLike,
  nowMs: number,
): { token: string | null; fromFragment: boolean } {
  const stored = safeGetItem(storage, PREVIEW_STORAGE_KEY)
  if (!stored || stored.length === 0) return { token: null, fromFragment: false }
  if (isTokenExpired(stored, nowMs)) {
    safeRemoveItem(storage, PREVIEW_STORAGE_KEY)
    return { token: '', fromFragment: true }
  }
  return { token: stored, fromFragment: false }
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

export function clearPreview(storage: StorageLike, doc: PreviewDocumentLike): void {
  safeRemoveItem(storage, PREVIEW_STORAGE_KEY)
  removePreviewStyle(doc)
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

function isSameActiveData(a: StorefrontPreviewData, b: StorefrontPreviewData): boolean {
  return (
    a.revision === b.revision &&
    a.state === b.state &&
    a.css === b.css &&
    (a.seo?.title ?? '') === (b.seo?.title ?? '') &&
    (a.seo?.description ?? '') === (b.seo?.description ?? '')
  )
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
  const now = deps.now ?? Date.now
  const setTimer = deps.setTimer ?? setTimeout
  const clearTimer = deps.clearTimer ?? clearTimeout
  const listeners = new Set<() => void>()

  let state: PreviewState = { status: 'idle' }
  let cache: { token: string; data: StorefrontPreviewData } | null = null
  let inFlight: { token: string; promise: Promise<PreviewState> } | null = null
  let expiryTimer: ReturnType<typeof setTimeout> | null = null
  let generation = 0

  const emit = () => {
    for (const listener of listeners) {
      listener()
    }
  }

  const cancelExpiry = () => {
    if (expiryTimer === null) return
    clearTimer(expiryTimer)
    expiryTimer = null
  }

  const setState = (next: PreviewState): PreviewState => {
    state = next
    emit()
    return state
  }

  const invalidate = (message: string, removeToken: boolean): PreviewState => {
    if (removeToken) {
      cancelExpiry()
      clearPreview(deps.storage, deps.document)
    } else {
      removePreviewStyle(deps.document)
    }
    cache = null
    return setState({ status: 'invalid', message })
  }

  const scheduleExpiry = (token: string) => {
    cancelExpiry()
    const expiryMs = parsePreviewTokenExpiryMs(token)
    if (expiryMs === null) return
    const delay = expiryMs - now()
    if (delay <= 0) {
      generation += 1
      inFlight = null
      invalidate(PREVIEW_INVALID_MESSAGE, true)
      return
    }
    expiryTimer = setTimer(
      () => {
        expiryTimer = null
        if (now() < expiryMs) {
          scheduleExpiry(token)
          return
        }
        generation += 1
        inFlight = null
        invalidate(PREVIEW_INVALID_MESSAGE, true)
      },
      Math.min(delay, MAX_TIMEOUT_MS),
    )
  }

  const applyActive = (token: string, data: StorefrontPreviewData): PreviewState => {
    const seo = data.seo ?? {}
    const normalized: StorefrontPreviewData = {
      revision: data.revision,
      state: data.state,
      css: data.css,
      seo,
    }
    if (
      state.status === 'active' &&
      cache?.token === token &&
      isSameActiveData(cache.data, normalized)
    ) {
      return state
    }
    applyPreviewStyle(deps.document, normalized.css)
    cache = { token, data: normalized }
    return setState({
      status: 'active',
      revision: normalized.revision,
      revisionState: normalized.state,
      css: normalized.css,
      seo: normalized.seo,
    })
  }

  const resetIdle = (): PreviewState => {
    if (cache === null) return state
    cancelExpiry()
    clearPreview(deps.storage, deps.document)
    cache = null
    return setState({ status: 'idle' })
  }

  const startResolve = (token: string, backgroundRefresh: boolean): Promise<PreviewState> => {
    const requestGen = ++generation
    const promise = deps
      .resolve(token)
      .then((data) => {
        if (requestGen !== generation) return state
        if (!isValidPreviewPayload(data)) {
          return invalidate(PREVIEW_INVALID_MESSAGE, true)
        }
        const applied = applyActive(token, data)
        scheduleExpiry(token)
        return applied
      })
      .catch((err: unknown) => {
        if (requestGen !== generation) return state
        const classified = classifyPreviewError(err)
        if (classified.permanent) {
          return invalidate(classified.message, true)
        }
        scheduleExpiry(token)
        // Keep an already-visible preview steady during transient refresh blips.
        if (backgroundRefresh && cache?.token === token && state.status === 'active') {
          return state
        }
        return invalidate(classified.message, false)
      })
      .finally(() => {
        if (inFlight?.promise === promise) {
          inFlight = null
        }
      })

    inFlight = { token, promise }
    return promise
  }

  const sync = async (): Promise<PreviewState> => {
    const { token, fromFragment } = consumePreviewToken(
      deps.location,
      deps.history,
      deps.storage,
      now(),
    )
    if (fromFragment && !token) {
      generation += 1
      inFlight = null
      return invalidate(PREVIEW_INVALID_MESSAGE, true)
    }
    if (!token) {
      return resetIdle()
    }
    if (!fromFragment && inFlight !== null && inFlight.token === token) {
      return inFlight.promise
    }
    const backgroundRefresh = !fromFragment && cache !== null && cache.token === token
    scheduleExpiry(token)
    if (backgroundRefresh) {
      // Refresh in the background so banner state (draft/live/history) never stays stale.
      return startResolve(token, true)
    }
    return startResolve(token, false)
  }

  const dismiss = (): PreviewState => {
    generation += 1
    inFlight = null
    cancelExpiry()
    clearPreview(deps.storage, deps.document)
    cache = null
    return setState({ status: 'idle' })
  }

  return {
    getSnapshot: () => state,
    subscribe: (listener) => {
      listeners.add(listener)
      return () => {
        listeners.delete(listener)
      }
    },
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
