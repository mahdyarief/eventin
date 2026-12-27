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

test('storage keys and queues are isolated per staff userId', () => {
  const storage = createMemoryStorage()
  assert.notEqual(
    storageKeyForEvent('evt-scope', 'user-a'),
    storageKeyForEvent('evt-scope', 'user-b'),
  )
  assert.notEqual(storageKeyForEvent('evt-scope', 'user-a'), storageKeyForEvent('evt-scope'))

  const a = enqueueScan(
    'evt-scope',
    { credential: { code: 'USERA111' }, gate: 'G1' },
    storage,
    'user-a',
  ).item
  const b = enqueueScan(
    'evt-scope',
    { credential: { code: 'USERB222' }, gate: 'G2' },
    storage,
    'user-b',
  ).item

  assert.equal(loadQueue('evt-scope', storage, 'user-a').length, 1)
  assert.equal(loadQueue('evt-scope', storage, 'user-a')[0].id, a.id)
  assert.equal(loadQueue('evt-scope', storage, 'user-b').length, 1)
  assert.equal(loadQueue('evt-scope', storage, 'user-b')[0].id, b.id)
  assert.equal(loadQueue('evt-scope', storage).length, 0)

  clearByStatuses('evt-scope', ['pending'], storage, 'user-a')
  assert.equal(loadQueue('evt-scope', storage, 'user-a').length, 0)
  assert.equal(loadQueue('evt-scope', storage, 'user-b').length, 1)
})

test('enqueueScan reports persisted=false when storage is missing or throws', () => {
  const missing = enqueueScan('evt-err', { credential: { code: 'FAIL1234' }, gate: 'G1' }, null)
  assert.equal(missing.persisted, false)
  assert.equal(missing.items.length, 1)

  const throwingStorage: StorageLike = {
    getItem: () => null,
    setItem: () => {
      throw new Error('QuotaExceededError')
    },
    removeItem: () => {},
  }
  const quota = enqueueScan(
    'evt-err',
    { credential: { code: 'FAIL5678' }, gate: 'G1' },
    throwingStorage,
  )
  assert.equal(quota.persisted, false)
  assert.equal(quota.items.length, 1)
})

test('markScanSynced redacts QR token and ticket code credentials in storage', () => {
  const storage = createMemoryStorage()
  const codeScan = enqueueScan(
    'evt-redact',
    { credential: { code: 'SECRET99' }, gate: 'G1' },
    storage,
    'staff-1',
  ).item
  const qrScan = enqueueScan(
    'evt-redact',
    { credential: { token: 'super-secret-qr-token-xyz' }, gate: 'G1' },
    storage,
    'staff-1',
  ).item

  markScanSynced(
    'evt-redact',
    codeScan.id,
    { result: 'accepted', name: 'Ali', checked_at: '2026-12-27T08:00:00Z' },
    storage,
    '2026-12-27T08:00:01Z',
    'staff-1',
  )
  markScanSynced(
    'evt-redact',
    qrScan.id,
    { result: 'accepted', name: 'Bima', checked_at: '2026-12-27T08:00:02Z' },
    storage,
    '2026-12-27T08:00:03Z',
    'staff-1',
  )

  const raw = storage.getItem(storageKeyForEvent('evt-redact', 'staff-1')) ?? ''
  assert.equal(raw.includes('SECRET99'), false)
  assert.equal(raw.includes('super-secret-qr-token-xyz'), false)

  const loaded = loadQueue('evt-redact', storage, 'staff-1')
  assert.equal(loaded.length, 2)
  assert.equal(loaded[0].credential, undefined)
  assert.equal(loaded[0].label, 'Kode (disamarkan)')
  assert.equal(loaded[1].credential, undefined)
  assert.equal(loaded[1].label, 'QR (disamarkan)')
})
