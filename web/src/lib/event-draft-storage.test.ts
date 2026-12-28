import assert from 'node:assert/strict'
import test from 'node:test'

import {
  clearEventDraft,
  eventDraftKey,
  formatDraftTime,
  mergeKnown,
  readEventDraft,
  writeEventDraft,
  type StorageLike,
} from './event-draft-storage.ts'

function memoryStorage(): StorageLike & { map: Map<string, string> } {
  const map = new Map<string, string>()
  return {
    map,
    getItem: (key) => map.get(key) ?? null,
    setItem: (key, value) => void map.set(key, value),
    removeItem: (key) => void map.delete(key),
  }
}

test('eventDraftKey scopes drafts per account and event ID', () => {
  assert.equal(eventDraftKey('u1'), 'eventin:event-draft:v1:u1:new')
  assert.equal(eventDraftKey('u1', ''), 'eventin:event-draft:v1:u1:new')
  assert.equal(eventDraftKey('u1', '   '), 'eventin:event-draft:v1:u1:new')
  assert.equal(eventDraftKey('u1', 'evt-1'), 'eventin:event-draft:v1:u1:evt-1')
  assert.notEqual(eventDraftKey('u1'), eventDraftKey('u2'))
  assert.notEqual(eventDraftKey('u1'), eventDraftKey('u1', 'evt-1'))
  assert.notEqual(eventDraftKey('u1', 'evt-1'), eventDraftKey('u1', 'evt-2'))
})

test('per-event draft can be written and cleared independently from new draft', () => {
  const storage = memoryStorage()
  const newKey = eventDraftKey('u1')
  const eventKey = eventDraftKey('u1', 'evt-42')
  writeEventDraft(storage, newKey, { fields: { title: 'Awal' } }, new Date(0))
  writeEventDraft(storage, eventKey, { fields: { title: 'Revisi' } }, new Date(1000))
  clearEventDraft(storage, newKey)
  assert.equal(readEventDraft(storage, newKey), null)
  assert.deepEqual(readEventDraft(storage, eventKey), {
    savedAt: new Date(1000).toISOString(),
    snapshot: { fields: { title: 'Revisi' } },
  })
})

test('write then read round-trips the snapshot', () => {
  const storage = memoryStorage()
  const key = eventDraftKey('u1')
  const at = writeEventDraft(storage, key, { fields: { title: 'Kajian' } }, new Date(0))
  assert.equal(at.getTime(), 0)
  assert.deepEqual(readEventDraft(storage, key), {
    savedAt: new Date(0).toISOString(),
    snapshot: { fields: { title: 'Kajian' } },
  })
})

test('read rejects corrupt JSON, foreign versions and bad shapes', () => {
  const storage = memoryStorage()
  const key = 'k'
  assert.equal(readEventDraft(storage, key), null)
  for (const raw of [
    '{oops',
    '[]',
    JSON.stringify({ version: 2, savedAt: new Date().toISOString(), snapshot: {} }),
    JSON.stringify({ version: 1, savedAt: 'nope', snapshot: {} }),
    JSON.stringify({ version: 1, savedAt: new Date().toISOString(), snapshot: 'x' }),
  ]) {
    storage.setItem(key, raw)
    assert.equal(readEventDraft(storage, key), null, raw)
  }
})

test('read and clear tolerate blocked storage; write reports it', () => {
  const blocked: StorageLike = {
    getItem: () => {
      throw new Error('denied')
    },
    setItem: () => {
      throw new Error('QuotaExceededError')
    },
    removeItem: () => {
      throw new Error('denied')
    },
  }
  assert.equal(readEventDraft(blocked, 'k'), null)
  assert.doesNotThrow(() => clearEventDraft(blocked, 'k'))
  assert.throws(() => writeEventDraft(blocked, 'k', {}))
  assert.throws(() => writeEventDraft(null, 'k', {}))
})

test('clear removes the draft', () => {
  const storage = memoryStorage()
  writeEventDraft(storage, 'k', {})
  clearEventDraft(storage, 'k')
  assert.equal(storage.map.size, 0)
})

test('mergeKnown keeps only known keys with matching kinds', () => {
  const base = { fields: { title: '', capacity: '' }, extras: { isPrivate: false, links: [] } }
  const merged = mergeKnown(base, {
    fields: { title: 'Kajian', capacity: 50, injected: 'x' },
    extras: { isPrivate: true, links: [{ label: 'a', url: 'https://a' }] },
    other: 1,
  })
  assert.deepEqual(merged, {
    fields: { title: 'Kajian', capacity: '' },
    extras: { isPrivate: true, links: [{ label: 'a', url: 'https://a' }] },
  })
  assert.equal(mergeKnown(base, null), base)
})

test('formatDraftTime uses 24-hour HH:MM', () => {
  assert.equal(formatDraftTime(new Date(2026, 0, 1, 7, 5)), '07:05')
  assert.equal(formatDraftTime(new Date(2026, 0, 1, 19, 45)), '19:45')
})
