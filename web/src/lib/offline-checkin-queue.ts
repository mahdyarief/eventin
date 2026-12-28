import {
  browserLocalStorage,
  createPersistentStorage,
  openIndexedDbStore,
  QUEUE_STORE,
  type StorageLike,
} from './offline-store.ts'

export type OfflineScanStatus = 'pending' | 'synced' | 'conflict' | 'failed'

export type OfflineScanCredential =
  { code: string } | { token: string } | { registration_id: string }

export interface OfflineScanServerResult {
  result: 'accepted' | 'already_checked_in' | 'checked_out'
  name: string
  checked_at: string
  checked_out_at?: string | null
  gate?: string
  session_title?: string
  reentry_count?: number
  message?: string
}

export interface OfflineScanItem {
  id: string
  eventId: string
  credential?: OfflineScanCredential
  label: string
  gate: string
  status: OfflineScanStatus
  queuedAt: string
  updatedAt: string
  attempts: number
  serverResult?: OfflineScanServerResult
  errorMessage?: string
}

export interface OfflineQueueSummary {
  total: number
  pending: number
  synced: number
  conflict: number
  failed: number
}

export type { StorageLike }

export interface EnqueueScanInput {
  id?: string
  credential: OfflineScanCredential
  gate: string
  now?: string
}

export interface SyncBatchResult {
  items: OfflineScanItem[]
  synced: number
  conflict: number
  failed: number
  deferred: number
}

const STORAGE_PREFIX = 'eventin:offline-checkin:v1:'
const VALID_STATUSES = new Set<OfflineScanStatus>(['pending', 'synced', 'conflict', 'failed'])

export function storageKeyForEvent(eventId: string, userId?: string): string {
  const scope = userId?.trim()
  if (scope) {
    return `${STORAGE_PREFIX}${encodeURIComponent(scope)}:${eventId}`
  }
  return `${STORAGE_PREFIX}${eventId}`
}

let persistentStorage: StorageLike | null = null
let persistentReady: Promise<StorageLike | null> | undefined

// IndexedDB once prepareOfflineQueueStorage has finished; localStorage before
// that and on browsers without IndexedDB.
function getDefaultStorage(): StorageLike | null {
  return persistentStorage ?? browserLocalStorage()
}

/**
 * Switches the default queue storage to IndexedDB, moving any queue left in
 * localStorage by older versions. Resolves to null (localStorage stays the
 * store) when IndexedDB is unavailable or the migration fails.
 */
export function prepareOfflineQueueStorage(): Promise<StorageLike | null> {
  persistentReady ??= (async () => {
    try {
      const kv = await openIndexedDbStore<string>(QUEUE_STORE)
      if (!kv) return null
      persistentStorage = await createPersistentStorage(kv, browserLocalStorage(), STORAGE_PREFIX)
    } catch {
      persistentStorage = null
    }
    return persistentStorage
  })()
  return persistentReady
}

export function createScanId(): string {
  if (typeof globalThis.crypto?.randomUUID === 'function') {
    return globalThis.crypto.randomUUID()
  }
  const bytes = new Uint8Array(16)
  if (typeof globalThis.crypto?.getRandomValues === 'function') {
    globalThis.crypto.getRandomValues(bytes)
  } else {
    for (let i = 0; i < bytes.length; i += 1) {
      bytes[i] = Math.floor(Math.random() * 256)
    }
  }
  bytes[6] = (bytes[6] & 0x0f) | 0x40
  bytes[8] = (bytes[8] & 0x3f) | 0x80
  const hex = Array.from(bytes, (b) => b.toString(16).padStart(2, '0')).join('')
  return `${hex.slice(0, 8)}-${hex.slice(8, 12)}-${hex.slice(12, 16)}-${hex.slice(16, 20)}-${hex.slice(20)}`
}

export function formatCredentialLabel(credential: OfflineScanCredential): string {
  if ('code' in credential) {
    return `Kode ${credential.code.trim().toUpperCase()}`
  }
  if ('registration_id' in credential) {
    const suffix = credential.registration_id.slice(-6)
    return `Peserta ••••${suffix}`
  }
  const trimmed = credential.token.trim()
  const suffix = trimmed.length > 4 ? trimmed.slice(-4) : trimmed
  return `QR ••••${suffix}`
}

export function isRetryableNetworkError(error: unknown): boolean {
  if (typeof navigator !== 'undefined' && navigator.onLine === false) {
    return true
  }
  if (!error || typeof error !== 'object') return false
  const err = error as {
    isAxiosError?: boolean
    code?: string
    response?: unknown
    message?: string
  }
  if (err.isAxiosError) {
    return !err.response || err.code === 'ECONNABORTED' || err.code === 'ERR_NETWORK'
  }
  if (err.code === 'ECONNABORTED' || err.code === 'ERR_NETWORK') return true
  const msg = typeof err.message === 'string' ? err.message.toLowerCase() : ''
  return msg.includes('network error') || msg.includes('failed to fetch') || msg.includes('timeout')
}

function isValidCredential(value: unknown): value is OfflineScanCredential {
  if (!value || typeof value !== 'object') return false
  const record = value as Record<string, unknown>
  if (typeof record.code === 'string' && record.code.trim().length > 0) return true
  if (typeof record.token === 'string' && record.token.trim().length > 0) return true
  if (typeof record.registration_id === 'string' && record.registration_id.trim().length > 0) {
    return true
  }
  return false
}

function redactSyncedLabel(item: OfflineScanItem): string {
  if (item.credential && 'code' in item.credential) {
    return 'Kode (disamarkan)'
  }
  if (item.credential && 'registration_id' in item.credential) {
    return 'Peserta (disamarkan)'
  }
  return 'QR (disamarkan)'
}

function isValidScanItem(value: unknown, eventId: string): value is OfflineScanItem {
  if (!value || typeof value !== 'object') return false
  const item = value as Partial<OfflineScanItem>
  if (typeof item.id !== 'string' || !item.id.trim()) return false
  if (item.eventId !== eventId) return false
  if (!item.status || !VALID_STATUSES.has(item.status)) return false
  if (item.status !== 'synced' && !isValidCredential(item.credential)) return false
  if (item.credential !== undefined && !isValidCredential(item.credential)) return false
  if (typeof item.label !== 'string') return false
  if (typeof item.gate !== 'string') return false
  if (typeof item.queuedAt !== 'string' || typeof item.updatedAt !== 'string') return false
  if (typeof item.attempts !== 'number' || Number.isNaN(item.attempts)) return false
  return true
}

export function loadQueue(
  eventId: string,
  storage: StorageLike | null = getDefaultStorage(),
  userId?: string,
): OfflineScanItem[] {
  if (!eventId || !storage) return []
  try {
    const raw = storage.getItem(storageKeyForEvent(eventId, userId))
    if (!raw) return []
    const parsed: unknown = JSON.parse(raw)
    if (!Array.isArray(parsed)) return []
    return parsed.filter((entry): entry is OfflineScanItem => isValidScanItem(entry, eventId))
  } catch {
    return []
  }
}

export function saveQueue(
  eventId: string,
  items: OfflineScanItem[],
  storage: StorageLike | null = getDefaultStorage(),
  userId?: string,
): boolean {
  if (!eventId || !storage) return false
  try {
    if (items.length === 0) {
      storage.removeItem(storageKeyForEvent(eventId, userId))
      return true
    }
    storage.setItem(storageKeyForEvent(eventId, userId), JSON.stringify(items))
    return true
  } catch {
    return false
  }
}

export function summarizeQueue(items: OfflineScanItem[]): OfflineQueueSummary {
  const summary: OfflineQueueSummary = {
    total: items.length,
    pending: 0,
    synced: 0,
    conflict: 0,
    failed: 0,
  }
  for (const item of items) {
    summary[item.status] += 1
  }
  return summary
}

export function enqueueScan(
  eventId: string,
  input: EnqueueScanInput,
  storage: StorageLike | null = getDefaultStorage(),
  userId?: string,
): { item: OfflineScanItem; items: OfflineScanItem[]; persisted: boolean } {
  const current = loadQueue(eventId, storage, userId)
  const id = input.id?.trim() || createScanId()
  const existing = current.find((entry) => entry.id === id)
  if (existing) {
    return { item: existing, items: current, persisted: true }
  }
  const timestamp = input.now ?? new Date().toISOString()
  const item: OfflineScanItem = {
    id,
    eventId,
    credential: input.credential,
    label: formatCredentialLabel(input.credential),
    gate: input.gate.trim(),
    status: 'pending',
    queuedAt: timestamp,
    updatedAt: timestamp,
    attempts: 0,
  }
  const items = [...current, item]
  const persisted = saveQueue(eventId, items, storage, userId)
  return { item, items, persisted }
}

function updateItem(
  eventId: string,
  id: string,
  updater: (item: OfflineScanItem, now: string) => OfflineScanItem,
  storage: StorageLike | null = getDefaultStorage(),
  now: string = new Date().toISOString(),
  userId?: string,
): OfflineScanItem[] {
  const current = loadQueue(eventId, storage, userId)
  let changed = false
  const items = current.map((item) => {
    if (item.id !== id) return item
    changed = true
    return updater(item, now)
  })
  if (changed) saveQueue(eventId, items, storage, userId)
  return items
}

export function markScanSynced(
  eventId: string,
  id: string,
  serverResult: OfflineScanServerResult,
  storage: StorageLike | null = getDefaultStorage(),
  now?: string,
  userId?: string,
): OfflineScanItem[] {
  return updateItem(
    eventId,
    id,
    (item, timestamp) => {
      const { credential: _redacted, ...rest } = item
      void _redacted
      return {
        ...rest,
        label: redactSyncedLabel(item),
        status: 'synced',
        updatedAt: timestamp,
        attempts: item.attempts + 1,
        serverResult,
        errorMessage: undefined,
      }
    },
    storage,
    now,
    userId,
  )
}

export function markScanConflict(
  eventId: string,
  id: string,
  serverResult: OfflineScanServerResult,
  storage: StorageLike | null = getDefaultStorage(),
  now?: string,
  userId?: string,
): OfflineScanItem[] {
  return updateItem(
    eventId,
    id,
    (item, timestamp) => ({
      ...item,
      status: 'conflict',
      updatedAt: timestamp,
      attempts: item.attempts + 1,
      serverResult,
      errorMessage: undefined,
    }),
    storage,
    now,
    userId,
  )
}

export function markScanFailed(
  eventId: string,
  id: string,
  errorMessage: string,
  storage: StorageLike | null = getDefaultStorage(),
  now?: string,
  userId?: string,
): OfflineScanItem[] {
  return updateItem(
    eventId,
    id,
    (item, timestamp) => ({
      ...item,
      status: 'failed',
      updatedAt: timestamp,
      attempts: item.attempts + 1,
      errorMessage,
    }),
    storage,
    now,
    userId,
  )
}

export function requeueScanForRetry(
  eventId: string,
  id: string,
  storage: StorageLike | null = getDefaultStorage(),
  now?: string,
  userId?: string,
): OfflineScanItem[] {
  return updateItem(
    eventId,
    id,
    (item, timestamp) => {
      if (item.status !== 'failed') return item
      return {
        ...item,
        status: 'pending',
        updatedAt: timestamp,
        errorMessage: undefined,
      }
    },
    storage,
    now,
    userId,
  )
}

export function removeScanItem(
  eventId: string,
  id: string,
  storage: StorageLike | null = getDefaultStorage(),
  userId?: string,
): OfflineScanItem[] {
  const items = loadQueue(eventId, storage, userId).filter((item) => item.id !== id)
  saveQueue(eventId, items, storage, userId)
  return items
}

export function clearByStatuses(
  eventId: string,
  statuses: OfflineScanStatus[],
  storage: StorageLike | null = getDefaultStorage(),
  userId?: string,
): OfflineScanItem[] {
  const excluded = new Set(statuses)
  const items = loadQueue(eventId, storage, userId).filter((item) => !excluded.has(item.status))
  saveQueue(eventId, items, storage, userId)
  return items
}

export interface SyncPendingOptions {
  storage?: StorageLike | null
  userId?: string
  isRetryableError?: (error: unknown) => boolean
  formatError?: (error: unknown) => string
  onUpdate?: (items: OfflineScanItem[]) => void
  now?: () => string
}

function defaultFormatError(error: unknown): string {
  if (error instanceof Error && error.message) return error.message
  return 'Gagal menyinkronkan scan ke server.'
}

export async function syncPendingScans(
  eventId: string,
  send: (item: OfflineScanItem) => Promise<OfflineScanServerResult>,
  options: SyncPendingOptions = {},
): Promise<SyncBatchResult> {
  const storage = options.storage === undefined ? getDefaultStorage() : options.storage
  const { userId } = options
  const isRetryable = options.isRetryableError ?? isRetryableNetworkError
  const formatError = options.formatError ?? defaultFormatError
  const now = options.now ?? (() => new Date().toISOString())

  const pending = loadQueue(eventId, storage, userId).filter((item) => item.status === 'pending')
  let items = loadQueue(eventId, storage, userId)
  let synced = 0
  let conflict = 0
  let failed = 0
  let deferred = 0

  for (let i = 0; i < pending.length; i += 1) {
    const entry = pending[i]
    try {
      const serverResult = await send(entry)
      if (serverResult.result === 'accepted') {
        items = markScanSynced(eventId, entry.id, serverResult, storage, now(), userId)
        synced += 1
      } else {
        items = markScanConflict(eventId, entry.id, serverResult, storage, now(), userId)
        conflict += 1
      }
      options.onUpdate?.(items)
    } catch (error) {
      if (isRetryable(error)) {
        deferred = pending.length - i
        items = updateItem(
          eventId,
          entry.id,
          (item, timestamp) => ({
            ...item,
            updatedAt: timestamp,
            errorMessage: 'Koneksi terputus saat sinkronisasi. Akan dicoba ulang otomatis.',
          }),
          storage,
          now(),
          userId,
        )
        options.onUpdate?.(items)
        break
      }
      items = markScanFailed(eventId, entry.id, formatError(error), storage, now(), userId)
      failed += 1
      options.onUpdate?.(items)
    }
  }

  return { items, synced, conflict, failed, deferred }
}
