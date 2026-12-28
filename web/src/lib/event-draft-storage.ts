// Local, per-account autosave for the "Buat acara" form. Kept free of app
// imports so node --test can exercise it directly.

export interface StorageLike {
  getItem: (key: string) => string | null
  setItem: (key: string, value: string) => void
  removeItem: (key: string) => void
}

export interface StoredEventDraft<Snapshot> {
  savedAt: string
  snapshot: Snapshot
}

const VERSION = 1

export function eventDraftKey(userId: string, eventId?: string): string {
  const scope = eventId?.trim() || 'new'
  return `eventin:event-draft:v${VERSION}:${userId}:${scope}`
}

/** Returns window.localStorage, or null when the browser blocks access. */
export function browserStorage(): StorageLike | null {
  try {
    return globalThis.localStorage ?? null
  } catch {
    return null
  }
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value)
}

/** Reads a stored draft; corrupt JSON, a foreign version or a blocked storage yields null. */
export function readEventDraft(
  storage: StorageLike | null,
  key: string,
): StoredEventDraft<unknown> | null {
  try {
    const raw = storage?.getItem(key)
    if (!raw) return null
    const parsed: unknown = JSON.parse(raw)
    if (!isRecord(parsed) || parsed.version !== VERSION) return null
    if (typeof parsed.savedAt !== 'string' || Number.isNaN(Date.parse(parsed.savedAt))) return null
    if (!isRecord(parsed.snapshot)) return null
    return { savedAt: parsed.savedAt, snapshot: parsed.snapshot }
  } catch {
    return null
  }
}

/** Writes the draft and returns its timestamp. Throws when storage is blocked or full. */
export function writeEventDraft(
  storage: StorageLike | null,
  key: string,
  snapshot: unknown,
  now = new Date(),
): Date {
  if (!storage) throw new Error('Penyimpanan browser tidak tersedia.')
  storage.setItem(key, JSON.stringify({ version: VERSION, savedAt: now.toISOString(), snapshot }))
  return now
}

export function clearEventDraft(storage: StorageLike | null, key: string): void {
  try {
    storage?.removeItem(key)
  } catch {
    // A blocked storage has nothing to clear.
  }
}

/**
 * Overlays untrusted stored values on a trusted base: only keys the base has,
 * and only values of the same kind, are taken. Nested records merge the same way.
 */
export function mergeKnown<T extends object>(base: T, raw: unknown): T {
  if (!isRecord(raw)) return base
  const entries = Object.entries(base).map(([key, baseValue]) => [
    key,
    mergeValue(baseValue, raw[key]),
  ])
  return Object.fromEntries(entries) as T
}

function mergeValue(baseValue: unknown, value: unknown): unknown {
  if (isRecord(baseValue)) return mergeKnown(baseValue, value)
  if (Array.isArray(baseValue)) return Array.isArray(value) ? value : baseValue
  return typeof value === typeof baseValue ? value : baseValue
}

/** 24-hour local time with a colon, e.g. "14:05". */
export function formatDraftTime(date: Date): string {
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${pad(date.getHours())}:${pad(date.getMinutes())}`
}
