import assert from 'node:assert/strict'
import test from 'node:test'

import {
  clearByStatuses,
  createScanId,
  enqueueScan,
  formatCredentialLabel,
  isRetryableNetworkError,
  loadQueue,
  markScanConflict,
  markScanFailed,
  markScanSynced,
  removeScanItem,
  requeueScanForRetry,
  storageKeyForEvent,
  summarizeQueue,
  syncPendingScans,
  type StorageLike,
} from './offline-checkin-queue.ts'

function createMemoryStorage(): StorageLike & { dump: () => Map<string, string> } {
  const map = new Map<string, string>()
  return {
    getItem: (key) => map.get(key) ?? null,
    setItem: (key, value) => {
      map.set(key, value)
    },
    removeItem: (key) => {
      map.delete(key)
    },
    dump: () => map,
  }
}

const UUID_V4_RE = /^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/i

test('createScanId returns a valid UUID v4 string', () => {
  const id1 = createScanId()
  const id2 = createScanId()
  assert.match(id1, UUID_V4_RE)
  assert.match(id2, UUID_V4_RE)
  assert.notEqual(id1, id2)
})

test('formatCredentialLabel hides raw QR token while keeping code readable', () => {
  assert.equal(formatCredentialLabel({ code: ' abcd1234 ' }), 'Kode ABCD1234')
  assert.equal(formatCredentialLabel({ token: 'secret-qr-token-9876' }), 'QR ••••9876')
  assert.equal(
    formatCredentialLabel({ registration_id: '11111111-2222-4333-8444-555555abcdef' }),
    'Peserta ••••abcdef',
  )
})

test('loadQueue returns empty array for empty or corrupted storage', () => {
  const storage = createMemoryStorage()
  assert.deepEqual(loadQueue('evt-1', storage), [])

  storage.setItem(storageKeyForEvent('evt-1'), '{not-json')
  assert.deepEqual(loadQueue('evt-1', storage), [])

  storage.setItem(storageKeyForEvent('evt-1'), JSON.stringify([{ bad: true }]))
  assert.deepEqual(loadQueue('evt-1', storage), [])
})

test('enqueueScan persists pending item with idempotency key and deduplicates same id', () => {
  const storage = createMemoryStorage()
  const first = enqueueScan(
    'evt-1',
    { id: '11111111-1111-4111-8111-111111111111', credential: { code: 'ABCD1234' }, gate: ' A ' },
    storage,
  )
  assert.equal(first.persisted, true)
  assert.equal(first.item.status, 'pending')
  assert.equal(first.item.gate, 'A')
  assert.equal(first.items.length, 1)

  const duplicate = enqueueScan(
    'evt-1',
    { id: '11111111-1111-4111-8111-111111111111', credential: { code: 'ABCD1234' }, gate: 'A' },
    storage,
  )
  assert.equal(duplicate.items.length, 1)
  assert.deepEqual(loadQueue('evt-1', storage), first.items)
})

test('status transitions and retry preserve the original idempotency key', () => {
  const storage = createMemoryStorage()
  const { item } = enqueueScan(
    'evt-2',
    { credential: { code: 'ZXCV9999' }, gate: 'Utama' },
    storage,
  )

  markScanFailed('evt-2', item.id, 'Server timeout', storage)
  let items = loadQueue('evt-2', storage)
  assert.equal(items[0].status, 'failed')
  assert.equal(items[0].attempts, 1)
  assert.equal(items[0].errorMessage, 'Server timeout')

  items = requeueScanForRetry('evt-2', item.id, storage)
  assert.equal(items[0].id, item.id)
  assert.equal(items[0].status, 'pending')
  assert.equal(items[0].errorMessage, undefined)

  items = markScanSynced(
    'evt-2',
    item.id,
    { result: 'accepted', name: 'Fulan', checked_at: '2026-12-27T08:00:00Z' },
    storage,
  )
  assert.equal(items[0].status, 'synced')
  assert.equal(items[0].serverResult?.name, 'Fulan')
})

test('conflict, summarize, remove, and clearByStatuses work as expected', () => {
  const storage = createMemoryStorage()
  const a = enqueueScan('evt-3', { credential: { code: 'AAAA1111' }, gate: 'G1' }, storage).item
  const b = enqueueScan('evt-3', { credential: { code: 'BBBB2222' }, gate: 'G1' }, storage).item
  const c = enqueueScan('evt-3', { credential: { code: 'CCCC3333' }, gate: 'G2' }, storage).item

  markScanSynced(
    'evt-3',
    a.id,
    { result: 'accepted', name: 'Ahmad', checked_at: '2026-12-27T08:00:00Z' },
    storage,
  )
  markScanConflict(
    'evt-3',
    b.id,
    {
      result: 'already_checked_in',
      name: 'Budi',
      checked_at: '2026-12-27T07:55:00Z',
      gate: 'G2',
      message: 'Sudah check-in di gerbang lain.',
    },
    storage,
  )

  const summary = summarizeQueue(loadQueue('evt-3', storage))
  assert.deepEqual(summary, { total: 3, pending: 1, synced: 1, conflict: 1, failed: 0 })

  const afterClear = clearByStatuses('evt-3', ['synced'], storage)
  assert.equal(afterClear.length, 2)
  assert.equal(afterClear[0].id, b.id)

  const afterRemove = removeScanItem('evt-3', c.id, storage)
  assert.equal(afterRemove.length, 1)
  assert.equal(afterRemove[0].id, b.id)
})

test('isRetryableNetworkError distinguishes network errors from HTTP rejections', () => {
  assert.equal(isRetryableNetworkError({ isAxiosError: true, response: undefined }), true)
  assert.equal(isRetryableNetworkError({ isAxiosError: true, code: 'ECONNABORTED' }), true)
  assert.equal(isRetryableNetworkError({ isAxiosError: true, response: { status: 403 } }), false)
  assert.equal(isRetryableNetworkError(new Error('Failed to fetch')), true)
  assert.equal(isRetryableNetworkError(new Error('Tiket dicabut')), false)
})

test('syncPendingScans handles accepted, conflict, permanent failure, and skips already resolved', async () => {
  const storage = createMemoryStorage()
  const s1 = enqueueScan('evt-4', { credential: { code: 'CODE0001' }, gate: 'G1' }, storage).item
  const s2 = enqueueScan('evt-4', { credential: { code: 'CODE0002' }, gate: 'G1' }, storage).item
  const s3 = enqueueScan('evt-4', { credential: { code: 'CODE0003' }, gate: 'G1' }, storage).item

  const seenIds: string[] = []
  const batch = await syncPendingScans(
    'evt-4',
    async (item) => {
      seenIds.push(item.id)
      if (item.id === s1.id) {
        return { result: 'accepted', name: 'Satu', checked_at: '2026-12-27T08:01:00Z' }
      }
      if (item.id === s2.id) {
        return {
          result: 'already_checked_in',
          name: 'Dua',
          checked_at: '2026-12-27T07:59:00Z',
          gate: 'G2',
        }
      }
      throw new Error('Tiket telah dicabut.')
    },
    { storage },
  )

  assert.deepEqual(seenIds, [s1.id, s2.id, s3.id])
  assert.equal(batch.synced, 1)
  assert.equal(batch.conflict, 1)
  assert.equal(batch.failed, 1)
  assert.equal(batch.deferred, 0)

  const rerun = await syncPendingScans(
    'evt-4',
    async () => {
      throw new Error('Should not be called')
    },
    { storage },
  )
  assert.deepEqual(
    {
      synced: rerun.synced,
      conflict: rerun.conflict,
      failed: rerun.failed,
      deferred: rerun.deferred,
    },
    { synced: 0, conflict: 0, failed: 0, deferred: 0 },
  )
})

test('syncPendingScans stops on retryable network error and preserves pending order', async () => {
  const storage = createMemoryStorage()
  const s1 = enqueueScan('evt-5', { credential: { code: 'NET00001' }, gate: 'G1' }, storage).item
  const s2 = enqueueScan('evt-5', { credential: { code: 'NET00002' }, gate: 'G1' }, storage).item

  const batch = await syncPendingScans(
    'evt-5',
    async () => {
      throw { isAxiosError: true, code: 'ERR_NETWORK' }
    },
    { storage },
  )

  assert.equal(batch.deferred, 2)
  assert.equal(batch.failed, 0)
  const stored = loadQueue('evt-5', storage)
  assert.equal(stored[0].id, s1.id)
  assert.equal(stored[0].status, 'pending')
  assert.equal(stored[1].id, s2.id)
  assert.equal(stored[1].status, 'pending')
})
