import assert from 'node:assert/strict'
import test from 'node:test'

import {
  createPersistentStorage,
  type AsyncKeyValueStore,
  type LegacyStorage,
} from './offline-store.ts'

const PREFIX = 'eventin:offline-checkin:v1:'

function memoryKv(initial: Array<[string, string]> = [], failWrites = false) {
  const map = new Map(initial)
  const kv: AsyncKeyValueStore<string> = {
    entries: async () => [...map],
    get: async (key) => map.get(key),
    set: async (key, value) => {
      if (failWrites) throw new Error('quota')
      map.set(key, value)
    },
    delete: async (key) => {
      map.delete(key)
    },
  }
  return { kv, map }
}

function memoryLegacy(initial: Record<string, string> = {}): LegacyStorage & {
  map: Map<string, string>
} {
  const map = new Map(Object.entries(initial))
  return {
    map,
    get length() {
      return map.size
    },
    key: (index) => [...map.keys()][index] ?? null,
    getItem: (key) => map.get(key) ?? null,
    setItem: (key, value) => {
      map.set(key, value)
    },
    removeItem: (key) => {
      map.delete(key)
    },
  }
}

const flush = () => new Promise((resolve) => setTimeout(resolve, 0))

test('migrates legacy localStorage queue once and leaves other keys alone', async () => {
  const legacy = memoryLegacy({ [`${PREFIX}u1:evt-1`]: '[1]', theme: 'dark' })
  const { kv, map } = memoryKv()

  const storage = await createPersistentStorage(kv, legacy, PREFIX)

  assert.equal(storage.getItem(`${PREFIX}u1:evt-1`), '[1]')
  assert.equal(map.get(`${PREFIX}u1:evt-1`), '[1]')
  assert.equal(legacy.map.has(`${PREFIX}u1:evt-1`), false)
  assert.equal(legacy.map.get('theme'), 'dark')
})

test('existing IndexedDB data wins over a stale legacy copy', async () => {
  const legacy = memoryLegacy({ [`${PREFIX}evt-1`]: '["old"]' })
  const { kv } = memoryKv([[`${PREFIX}evt-1`, '["new"]']])

  const storage = await createPersistentStorage(kv, legacy, PREFIX)

  assert.equal(storage.getItem(`${PREFIX}evt-1`), '["new"]')
  assert.equal(legacy.map.size, 0)
})

test('keeps legacy data when the migration write fails', async () => {
  const legacy = memoryLegacy({ [`${PREFIX}evt-1`]: '[1]' })
  const { kv } = memoryKv([], true)

  await assert.rejects(createPersistentStorage(kv, legacy, PREFIX))
  assert.equal(legacy.map.get(`${PREFIX}evt-1`), '[1]')
})

test('writes through to IndexedDB and reads synchronously from memory', async () => {
  const { kv, map } = memoryKv()
  const storage = await createPersistentStorage(kv, null, PREFIX)

  storage.setItem('k', 'v')
  assert.equal(storage.getItem('k'), 'v')
  await flush()
  assert.equal(map.get('k'), 'v')

  storage.removeItem('k')
  assert.equal(storage.getItem('k'), null)
  await flush()
  assert.equal(map.has('k'), false)
})

test('parks a write in localStorage when IndexedDB refuses it', async () => {
  const legacy = memoryLegacy()
  const { kv } = memoryKv([], true)
  const storage = await createPersistentStorage(kv, legacy, PREFIX)

  storage.setItem(`${PREFIX}evt-1`, '[1]')
  await flush()
  assert.equal(legacy.map.get(`${PREFIX}evt-1`), '[1]')
})
