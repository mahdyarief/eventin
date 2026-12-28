// IndexedDB persistence for offline check-in. Kept free of app imports so
// node --test can exercise the cache and migration logic with an in-memory
// store; the IndexedDB adapter itself only runs in the browser.

export interface StorageLike {
  getItem(key: string): string | null
  setItem(key: string, value: string): void
  removeItem(key: string): void
}

/** window.localStorage, which can also list its keys for the one-time migration. */
export interface LegacyStorage extends StorageLike {
  readonly length: number
  key(index: number): string | null
}

export interface AsyncKeyValueStore<T> {
  entries(): Promise<Array<[string, T]>>
  get(key: string): Promise<T | undefined>
  set(key: string, value: T): Promise<void>
  delete(key: string): Promise<void>
}

const DB_NAME = 'eventin-offline'
const DB_VERSION = 1
export const QUEUE_STORE = 'checkin-queue'
export const MANIFEST_STORE = 'checkin-manifest'

let dbPromise: Promise<IDBDatabase | null> | undefined

function openDatabase(): Promise<IDBDatabase | null> {
  dbPromise ??= new Promise((resolve) => {
    try {
      const factory = globalThis.indexedDB
      if (!factory) return resolve(null)
      const request = factory.open(DB_NAME, DB_VERSION)
      request.onupgradeneeded = () => {
        for (const name of [QUEUE_STORE, MANIFEST_STORE]) {
          if (!request.result.objectStoreNames.contains(name)) {
            request.result.createObjectStore(name)
          }
        }
      }
      request.onsuccess = () => resolve(request.result)
      request.onerror = () => resolve(null)
      request.onblocked = () => resolve(null)
    } catch {
      // Private mode or a disabled IndexedDB throws on open: fall back.
      resolve(null)
    }
  })
  return dbPromise
}

function transact<T>(
  db: IDBDatabase,
  storeName: string,
  mode: IDBTransactionMode,
  action: (store: IDBObjectStore) => T,
): Promise<T> {
  return new Promise((resolve, reject) => {
    const tx = db.transaction(storeName, mode)
    const result = action(tx.objectStore(storeName))
    tx.oncomplete = () => resolve(result)
    tx.onerror = () => reject(tx.error)
    tx.onabort = () => reject(tx.error)
  })
}

/** Opens one object store of the offline database, or null without IndexedDB. */
export async function openIndexedDbStore<T>(
  storeName: string,
): Promise<AsyncKeyValueStore<T> | null> {
  const db = await openDatabase()
  if (!db) return null
  return {
    entries: () =>
      transact(db, storeName, 'readonly', (store) => {
        const out: Array<[string, T]> = []
        store.openCursor().onsuccess = (event) => {
          const cursor = (event.target as IDBRequest<IDBCursorWithValue | null>).result
          if (!cursor) return
          out.push([String(cursor.key), cursor.value as T])
          cursor.continue()
        }
        return out
      }),
    get: async (key) => {
      const request = await transact(db, storeName, 'readonly', (store) => store.get(key))
      return request.result as T | undefined
    },
    set: (key, value) =>
      transact(db, storeName, 'readwrite', (store) => {
        store.put(value, key)
      }),
    delete: (key) =>
      transact(db, storeName, 'readwrite', (store) => {
        store.delete(key)
      }),
  }
}

export function browserLocalStorage(): LegacyStorage | null {
  try {
    return globalThis.localStorage ?? null
  } catch {
    return null
  }
}

function legacyKeys(legacy: LegacyStorage, prefix: string): string[] {
  const keys: string[] = []
  for (let i = 0; i < legacy.length; i += 1) {
    const key = legacy.key(i)
    if (key?.startsWith(prefix)) keys.push(key)
  }
  return keys
}

/**
 * Loads every entry of kv into memory, moves the legacy localStorage entries
 * under prefix into kv (once: they are removed after a successful copy), and
 * returns a synchronous StorageLike that writes through to kv.
 *
 * shortcut: the memory copy is per tab, so two tabs scanning the same event
 * do not see each other's queue until reload; add a BroadcastChannel if
 * multi-tab scanning becomes a workflow.
 */
export async function createPersistentStorage(
  kv: AsyncKeyValueStore<string>,
  legacy: LegacyStorage | null,
  prefix: string,
): Promise<StorageLike> {
  const cache = new Map(await kv.entries())
  for (const key of legacy ? legacyKeys(legacy, prefix) : []) {
    const value = legacy!.getItem(key)
    if (value !== null && !cache.has(key)) {
      await kv.set(key, value)
      cache.set(key, value)
    }
    legacy!.removeItem(key)
  }

  // A failed IndexedDB write must not lose a scan: park it in localStorage,
  // where the next start migrates it back.
  const keepInLegacy = (key: string, value: string) => () => {
    try {
      legacy?.setItem(key, value)
    } catch {
      // Both stores refused; the memory copy still lives until the tab closes.
    }
  }

  return {
    getItem: (key) => cache.get(key) ?? null,
    setItem: (key, value) => {
      cache.set(key, value)
      kv.set(key, value).catch(keepInLegacy(key, value))
    },
    removeItem: (key) => {
      cache.delete(key)
      kv.delete(key).catch(() => undefined)
    },
  }
}
