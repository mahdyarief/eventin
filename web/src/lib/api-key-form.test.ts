import assert from 'node:assert/strict'
import { registerHooks } from 'node:module'
import test from 'node:test'

import { QueryClient } from '@tanstack/react-query'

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

function localDateInput(date: Date): string {
  const year = String(date.getFullYear())
  const month = String(date.getMonth() + 1).padStart(2, '0')
  const day = String(date.getDate()).padStart(2, '0')
  return `${year}-${month}-${day}`
}

test('specific date rejects empty, malformed, and past dates with a message', () => {
  const empty = expiryPayload('date', '', NOW)
  assert.equal(empty.ok, false)
  if (!empty.ok) assert.ok(empty.message.length > 0)

  const invalid = expiryPayload('date', '2027-02-30', NOW)
  assert.equal(invalid.ok, false)
  if (!invalid.ok) assert.ok(invalid.message.length > 0)

  const yesterday = localDateInput(new Date(NOW.getFullYear(), NOW.getMonth(), NOW.getDate() - 1))
  const past = expiryPayload('date', yesterday, NOW)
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
  assert.equal(formatExpiryDate(new Date(2027, 3, 2, 12, 0, 0).toISOString()), '2 April 2027')
})

test('create mutation invokes caller onSuccess without waiting for list invalidation', async () => {
  const invalidated: unknown[] = []
  let releaseInvalidation!: () => void
  const pendingInvalidation = new Promise<void>((resolve) => {
    releaseInvalidation = resolve
  })

  const stubClient = new QueryClient()
  stubClient.invalidateQueries = (filters) => {
    invalidated.push(filters?.queryKey)
    return pendingInvalidation
  }

  const fakeCreated = {
    id: '019b0000-0000-7000-8000-000000000001',
    name: 'Agent Desain',
    key_prefix: 'evk_test',
    key: 'evk_test_one_time_secret',
    scopes: ['events.view'],
    last_used_at: null,
    expires_at: null,
    revoked_at: null,
    created_by: '019b0000-0000-7000-8000-000000000002',
    created_by_name: 'Ahmad',
    created_at: NOW.toISOString(),
  }

  const globals = globalThis as {
    __eventinTestQueryClient?: QueryClient
    __eventinTestCreatedKey?: typeof fakeCreated
  }
  globals.__eventinTestQueryClient = stubClient
  globals.__eventinTestCreatedKey = fakeCreated

  const hooks = registerHooks({
    resolve(specifier, context, nextResolve) {
      if (specifier === '@/lib/providers/react-query') {
        return { url: 'eventin-test:react-query', shortCircuit: true }
      }
      if (specifier === '../services/api-key') {
        return { url: 'eventin-test:api-key-service', shortCircuit: true }
      }
      if (specifier === './access') {
        return { url: 'eventin-test:access-queries', shortCircuit: true }
      }
      return nextResolve(specifier, context)
    },
    load(url, context, nextLoad) {
      if (url === 'eventin-test:react-query') {
        return {
          format: 'module',
          shortCircuit: true,
          source: 'export const getQueryClient = () => globalThis.__eventinTestQueryClient;',
        }
      }
      if (url === 'eventin-test:api-key-service') {
        return {
          format: 'module',
          shortCircuit: true,
          source:
            'export const apiKeyServices = { create: async () => ({ data: { data: globalThis.__eventinTestCreatedKey } }), list: async () => ({ data: { data: [] } }), revoke: async () => ({ data: {} }) };',
        }
      }
      if (url === 'eventin-test:access-queries') {
        return {
          format: 'module',
          shortCircuit: true,
          source: "export const accessKeys = { all: ['admin-access'] };",
        }
      }
      return nextLoad(url, context)
    },
  })

  let timer: ReturnType<typeof setTimeout> | undefined
  try {
    const { apiKeyQueries, apiKeyKeys } = await import('./api/queries/api-key.ts')
    const mutation = stubClient.getMutationCache().build(stubClient, apiKeyQueries.create)

    // Must settle immediately even though pendingInvalidation has not resolved yet.
    const timeout = new Promise<never>((_, reject) => {
      timer = setTimeout(
        () => reject(new Error('create mutation waited for list invalidation')),
        1000,
      )
    })
    const created = await Promise.race([
      mutation.execute({
        name: 'Agent Desain',
        scopes: ['events.view'],
        never_expires: true,
      }),
      timeout,
    ])

    assert.equal(created.key, fakeCreated.key)
    assert.deepEqual(invalidated, [apiKeyKeys.all, ['admin-access']])
    assert.equal(mutation.state.status, 'success')

    const onSuccessResult = apiKeyQueries.create.onSuccess?.(
      fakeCreated,
      { name: 'Agent Desain', scopes: ['events.view'], never_expires: true },
      undefined,
      {
        client: stubClient,
        meta: undefined,
        mutationKey: undefined,
      },
    )
    assert.equal(onSuccessResult, undefined)
  } finally {
    if (timer !== undefined) clearTimeout(timer)
    releaseInvalidation()
    hooks.deregister()
    delete globals.__eventinTestQueryClient
    delete globals.__eventinTestCreatedKey
  }
})
