import assert from 'node:assert/strict'
import { registerHooks } from 'node:module'
import test from 'node:test'

import { QueryClient } from '@tanstack/react-query'

import {
  canRestoreDefault,
  currentLiveRevision,
  errorHttpStatus,
  isConflictError,
  isSafePreviewUrl,
  restoreDialogCopy,
  revisionActorLabel,
  revisionRowActions,
  revisionStateBadge,
  swatchesLabel,
} from './storefront-revision.ts'

test('revisionActorLabel handles all four combinations of user and API key', () => {
  assert.equal(
    revisionActorLabel({ created_by_name: 'Ahmad', api_key_name: 'Agent Desain' }),
    'Ahmad lewat kunci Agent Desain',
  )
  assert.equal(revisionActorLabel({ created_by_name: 'Ahmad', api_key_name: null }), 'Ahmad')
  assert.equal(
    revisionActorLabel({ created_by_name: null, api_key_name: 'Agent Desain' }),
    'Pengguna dihapus lewat kunci Agent Desain',
  )
  assert.equal(
    revisionActorLabel({ created_by_name: null, api_key_name: null }),
    'Pengguna dihapus',
  )
  assert.equal(
    revisionActorLabel({ created_by_name: '   ', api_key_name: '   ' }),
    'Pengguna dihapus',
  )
})

test('revisionStateBadge maps live, draft, and history states', () => {
  assert.deepEqual(revisionStateBadge('live'), { label: 'Tayang', variant: 'success' })
  assert.deepEqual(revisionStateBadge('draft'), { label: 'Draf', variant: 'secondary' })
  assert.equal(revisionStateBadge('history'), null)
})

test('revisionRowActions enforces publish permission and hides restore on live row', () => {
  assert.deepEqual(revisionRowActions({ state: 'live' }, true), {
    canPreview: true,
    canRestore: false,
  })
  assert.deepEqual(revisionRowActions({ state: 'draft' }, true), {
    canPreview: true,
    canRestore: true,
  })
  assert.deepEqual(revisionRowActions({ state: 'history' }, true), {
    canPreview: true,
    canRestore: true,
  })
  assert.deepEqual(revisionRowActions({ state: 'live' }, false), {
    canPreview: true,
    canRestore: false,
  })
  assert.deepEqual(revisionRowActions({ state: 'draft' }, false), {
    canPreview: true,
    canRestore: false,
  })
  assert.deepEqual(revisionRowActions({ state: 'history' }, false), {
    canPreview: true,
    canRestore: false,
  })
})

test('currentLiveRevision and canRestoreDefault derive live revision from loaded rows', () => {
  const onlyHistory = [
    { number: 3, state: 'draft' as const },
    { number: 2, state: 'history' as const },
  ]
  assert.equal(currentLiveRevision(onlyHistory), 0)
  assert.equal(canRestoreDefault(onlyHistory, true), false)

  const withLive = [
    { number: 5, state: 'draft' as const },
    { number: 4, state: 'live' as const },
    { number: 3, state: 'history' as const },
  ]
  assert.equal(currentLiveRevision(withLive), 4)
  assert.equal(canRestoreDefault(withLive, true), true)
  assert.equal(canRestoreDefault(withLive, false), false)
})

test('restoreDialogCopy returns exact confirmation messages for revision and default', () => {
  assert.deepEqual(restoreDialogCopy(5), {
    title: 'Pulihkan revisi 5?',
    description:
      'Tampilan revisi 5 akan langsung terlihat pengunjung. Draf yang belum terbit akan dibuang.',
    confirmLabel: 'Pulihkan',
  })
  assert.deepEqual(restoreDialogCopy(0), {
    title: 'Kembali ke tampilan bawaan?',
    description:
      'Tampilan bawaan akan langsung terlihat pengunjung. Draf yang belum terbit akan dibuang.',
    confirmLabel: 'Pulihkan',
  })
})

test('swatchesLabel produces descriptive Indonesian alt text', () => {
  assert.equal(
    swatchesLabel({ background: '#faf9f4', primary: '#1c6b45', accent: '#e9f2ec' }),
    'Contoh warna: latar #faf9f4, utama #1c6b45, aksen #e9f2ec',
  )
})

test('errorHttpStatus and isConflictError recognize HTTP 409 only', () => {
  assert.equal(errorHttpStatus({ response: { status: 409 } }), 409)
  assert.equal(isConflictError({ response: { status: 409 } }), true)
  assert.equal(isConflictError({ response: { status: 422 } }), false)
  assert.equal(isConflictError({ response: { status: 404 } }), false)
  assert.equal(isConflictError(new Error('network')), false)
  assert.equal(isConflictError(undefined), false)
})

test('isSafePreviewUrl allows relative paths and http(s) URLs only', () => {
  assert.equal(isSafePreviewUrl('/?preview=abc'), true)
  assert.equal(isSafePreviewUrl('https://eventin.test/?preview=abc'), true)
  assert.equal(isSafePreviewUrl('http://localhost:8080/?preview=abc'), true)
  assert.equal(isSafePreviewUrl('//evil.example/steal'), false)
  assert.equal(isSafePreviewUrl('javascript:alert(1)'), false)
  assert.equal(isSafePreviewUrl('data:text/html,<script>alert(1)</script>'), false)
  assert.equal(isSafePreviewUrl('   '), false)
})

test('storefrontQueries.rollback disables automatic retry and does not swallow 409', async () => {
  let rollbackCalls = 0
  const invalidated: unknown[] = []
  const stubClient = new QueryClient()
  stubClient.invalidateQueries = async (filters) => {
    invalidated.push(filters?.queryKey)
  }

  const globals = globalThis as {
    __eventinTestStorefrontClient?: QueryClient
    __eventinTestRollback?: (body: unknown) => Promise<unknown>
    __eventinTestRevisions?: (params: unknown) => Promise<unknown>
  }
  globals.__eventinTestStorefrontClient = stubClient
  globals.__eventinTestRollback = async () => {
    rollbackCalls += 1
    const err = new Error('Conflict') as Error & { response?: { status: number; data: unknown } }
    err.response = {
      status: 409,
      data: { message: 'Tampilan sudah berubah. Revisi terbaru 8; muat ulang, lalu coba lagi.' },
    }
    throw err
  }
  globals.__eventinTestRevisions = async (params) => ({
    data: {
      data: [
        {
          number: 4,
          schema_version: 1,
          note: 'Biru',
          state: 'live',
          restored_from: null,
          created_by_name: 'Ahmad',
          api_key_name: null,
          created_at: '2027-01-02T03:00:00Z',
          published_at: '2027-01-02T03:01:00Z',
          swatches: { background: '#faf9f4', primary: '#1d5f8a', accent: '#e3eff8' },
        },
      ],
      metadata: { next_before: (params as { before?: number }).before ? null : 4 },
    },
  })

  const hooks = registerHooks({
    resolve(specifier, context, nextResolve) {
      if (specifier === '@/lib/providers/react-query') {
        return { url: 'eventin-test:sf-react-query', shortCircuit: true }
      }
      if (specifier === '../services/storefront') {
        return { url: 'eventin-test:sf-service', shortCircuit: true }
      }
      if (specifier === './access') {
        return { url: 'eventin-test:sf-access', shortCircuit: true }
      }
      return nextResolve(specifier, context)
    },
    load(url, context, nextLoad) {
      if (url === 'eventin-test:sf-react-query') {
        return {
          format: 'module',
          shortCircuit: true,
          source: 'export const getQueryClient = () => globalThis.__eventinTestStorefrontClient;',
        }
      }
      if (url === 'eventin-test:sf-service') {
        return {
          format: 'module',
          shortCircuit: true,
          source:
            'export const storefrontServices = { rollback: (b) => globalThis.__eventinTestRollback(b), revisions: (p) => globalThis.__eventinTestRevisions(p), preview: async () => ({ data: { data: { url: "/", expires_at: "" } } }) };',
        }
      }
      if (url === 'eventin-test:sf-access') {
        return {
          format: 'module',
          shortCircuit: true,
          source: "export const accessKeys = { all: ['admin-access'] };",
        }
      }
      return nextLoad(url, context)
    },
  })

  try {
    const { storefrontQueries, storefrontKeys } = await import('./api/queries/storefront.ts')
    assert.equal(storefrontQueries.rollback.retry, false)
    assert.equal(storefrontQueries.preview.retry, false)

    const mutation = stubClient.getMutationCache().build(stubClient, storefrontQueries.rollback)
    await assert.rejects(() => mutation.execute({ revision: 2, expected_live_revision: 3 }))
    assert.equal(rollbackCalls, 1)
    assert.deepEqual(invalidated, [])

    globals.__eventinTestRollback = async () => ({
      data: {
        data: {
          revision: 5,
          live_revision: 5,
          draft_revision: null,
          head_revision: 5,
          config: { schema_version: 1, theme: {}, seo: {} },
          resolved_theme: {},
          contrast: [],
        },
      },
    })
    const okMutation = stubClient.getMutationCache().build(stubClient, storefrontQueries.rollback)
    await okMutation.execute({ revision: 2, expected_live_revision: 4 })
    assert.deepEqual(invalidated, [storefrontKeys.all, ['admin-access']])

    const opts = storefrontQueries.revisions(10)
    assert.equal(opts.getNextPageParam({ items: [], next_before: 4 }, [], null, []), 4)
    assert.equal(opts.getNextPageParam({ items: [], next_before: null }, [], null, []), undefined)
  } finally {
    hooks.deregister()
    delete globals.__eventinTestStorefrontClient
    delete globals.__eventinTestRollback
    delete globals.__eventinTestRevisions
  }
})
