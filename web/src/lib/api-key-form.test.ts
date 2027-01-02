import assert from 'node:assert/strict'
import test from 'node:test'

import {
  DEFAULT_EXPIRY_CHOICE,
  STALE_DAYS,
  apiKeyStatus,
  expiryPayload,
  formatExpiryDate,
  isStale,
  type APIKeyLifecycle,
} from './api-key-form.ts'

const DAY_MS = 24 * 60 * 60 * 1000
const NOW = new Date('2027-01-02T03:00:00.000Z')

function baseKey(overrides: Partial<APIKeyLifecycle> = {}): APIKeyLifecycle {
  return {
    last_used_at: null,
    expires_at: null,
    revoked_at: null,
    created_at: NOW.toISOString(),
    ...overrides,
  }
}

test('default expiry choice is 90 days', () => {
  assert.equal(DEFAULT_EXPIRY_CHOICE, '90')
})

test('preset expiry choices send only expires_at set N days ahead', () => {
  for (const choice of ['30', '90', '365'] as const) {
    const result = expiryPayload(choice, '', NOW)
    assert.equal(result.ok, true)
    if (!result.ok) continue
    assert.deepEqual(Object.keys(result.payload), ['expires_at'])
    assert.equal(
      result.payload.expires_at,
      new Date(NOW.getTime() + Number(choice) * DAY_MS).toISOString(),
    )
  }
})

test('never expiry choice sends only never_expires true', () => {
  const result = expiryPayload('never', '', NOW)
  assert.equal(result.ok, true)
  if (!result.ok) return
  assert.deepEqual(Object.keys(result.payload), ['never_expires'])
  assert.equal(result.payload.never_expires, true)
})

test('specific date sends only expires_at at 23:59:59 local time', () => {
  const result = expiryPayload('date', '2027-04-02', NOW)
  assert.equal(result.ok, true)
  if (!result.ok) return
  assert.deepEqual(Object.keys(result.payload), ['expires_at'])
  assert.equal(result.payload.expires_at, new Date(2027, 3, 2, 23, 59, 59, 0).toISOString())
})

test('specific date rejects empty, malformed, and past dates with a message', () => {
  const empty = expiryPayload('date', '', NOW)
  assert.equal(empty.ok, false)
  if (!empty.ok) assert.ok(empty.message.length > 0)

  const invalid = expiryPayload('date', '2027-02-30', NOW)
  assert.equal(invalid.ok, false)
  if (!invalid.ok) assert.ok(invalid.message.length > 0)

  const past = expiryPayload('date', '2027-01-01', NOW)
  assert.equal(past.ok, false)
  if (!past.ok) assert.ok(past.message.length > 0)
})

test('isStale flags active keys at 90 days and not at 89 days', () => {
  const at89 = new Date(NOW.getTime() - (STALE_DAYS - 1) * DAY_MS).toISOString()
  const at90 = new Date(NOW.getTime() - STALE_DAYS * DAY_MS).toISOString()

  assert.equal(isStale(baseKey({ last_used_at: at89 }), NOW), false)
  assert.equal(isStale(baseKey({ last_used_at: at90 }), NOW), true)
})

test('isStale falls back to created_at when key has never been used', () => {
  const created89 = new Date(NOW.getTime() - (STALE_DAYS - 1) * DAY_MS).toISOString()
  const created90 = new Date(NOW.getTime() - STALE_DAYS * DAY_MS).toISOString()

  assert.equal(isStale(baseKey({ created_at: created89, last_used_at: null }), NOW), false)
  assert.equal(isStale(baseKey({ created_at: created90, last_used_at: null }), NOW), true)
})

test('isStale returns false for revoked or expired keys', () => {
  const old = new Date(NOW.getTime() - 120 * DAY_MS).toISOString()
  const revoked = baseKey({ created_at: old, last_used_at: old, revoked_at: NOW.toISOString() })
  const expired = baseKey({ created_at: old, last_used_at: old, expires_at: NOW.toISOString() })

  assert.equal(apiKeyStatus(revoked, NOW), 'revoked')
  assert.equal(isStale(revoked, NOW), false)
  assert.equal(apiKeyStatus(expired, NOW), 'expired')
  assert.equal(isStale(expired, NOW), false)
})

test('formatExpiryDate formats Indonesian long date', () => {
  assert.equal(formatExpiryDate('2027-04-02T03:00:00.000Z'), '2 April 2027')
})
