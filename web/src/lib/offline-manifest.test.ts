import assert from 'node:assert/strict'
import { createHash } from 'node:crypto'
import test from 'node:test'

import type { OfflineManifest, OfflineManifestTicket } from './api/models/offline-manifest.ts'
import {
  loadOfflineManifest,
  manifestKey,
  markTicketCheckedIn,
  normalizeTicketCode,
  saveOfflineManifest,
  sha256Hex,
  validateOfflineCode,
  type ManifestStore,
} from './offline-manifest.ts'

const hash = (value: string) => createHash('sha256').update(value).digest('hex')

function ticket(
  code: string,
  status: OfflineManifestTicket['status'],
  token = `tok-${code}`,
): OfflineManifestTicket {
  return {
    code_hash: hash(code),
    token_hash: hash(token),
    status,
    session_id: null,
    gate: '',
    initials: 'B.S.',
    updated_at: '2026-01-01T00:00:00Z',
  }
}

const manifest: OfflineManifest = {
  event_id: 'evt-1',
  generated_at: '2026-01-01T00:00:00Z',
  tickets: [
    ticket('ACTIVE234567', 'active', 'Qr-Token-Case'),
    ticket('USED23456789', 'checked_in'),
    ticket('REVOKED23456', 'revoked'),
    ticket('CANCEL234567', 'cancelled'),
  ],
}

test('sha256Hex matches the server digest', async () => {
  assert.equal(await sha256Hex('ABC'), hash('ABC'))
})

test('normalizeTicketCode follows the server rule', () => {
  assert.equal(normalizeTicketCode(' acti-ve23 4567 '), 'ACTIVE234567')
})

test('validateOfflineCode maps every ticket state', async () => {
  assert.equal((await validateOfflineCode(manifest, 'active-2345 67')).result, 'valid')
  assert.equal((await validateOfflineCode(manifest, 'USED23456789')).result, 'already_checked_in')
  assert.equal((await validateOfflineCode(manifest, 'REVOKED23456')).result, 'revoked')
  assert.equal((await validateOfflineCode(manifest, 'CANCEL234567')).result, 'revoked')
  assert.equal((await validateOfflineCode(manifest, 'UNKNOWN23456')).result, 'not_found')
  assert.equal((await validateOfflineCode(manifest, '   ')).result, 'not_found')
})

test('validateOfflineCode matches QR tokens without changing their case', async () => {
  assert.equal((await validateOfflineCode(manifest, 'Qr-Token-Case')).result, 'valid')
  assert.equal((await validateOfflineCode(manifest, 'qr-token-case')).result, 'not_found')
})

test('markTicketCheckedIn refuses a second offline scan', async () => {
  const first = await validateOfflineCode(manifest, 'ACTIVE234567')
  const next = markTicketCheckedIn(manifest, first.ticket!, '2026-01-02T00:00:00Z')
  assert.equal((await validateOfflineCode(next, 'ACTIVE234567')).result, 'already_checked_in')
  assert.equal(manifest.tickets[0].status, 'active', 'original manifest is not mutated')
})

test('manifests are stored per event and per user', async () => {
  const map = new Map<string, OfflineManifest>()
  const store: ManifestStore = {
    entries: async () => [...map],
    get: async (key) => map.get(key),
    set: async (key, value) => {
      map.set(key, value)
    },
    delete: async (key) => {
      map.delete(key)
    },
  }
  await saveOfflineManifest('evt-1', 'user-a', manifest, store)

  assert.deepEqual(await loadOfflineManifest('evt-1', 'user-a', store), manifest)
  assert.equal(await loadOfflineManifest('evt-1', 'user-b', store), null)
  assert.equal(await loadOfflineManifest('evt-2', 'user-a', store), null)
  assert.notEqual(manifestKey('evt-1', 'a:b'), manifestKey('evt-1', 'a'))
})
