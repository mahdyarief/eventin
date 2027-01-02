import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { registerHooks } from 'node:module'
import test from 'node:test'

import { QueryClient } from '@tanstack/react-query'

import {
  buildRollbackPayload,
  canRestoreDefault,
  createRestoreRequest,
  errorHttpStatus,
  isConflictError,
  isDefaultStorefrontConfig,
  isSafePreviewUrl,
  liveRevisionStatus,
  resolveRollbackError,
  restoreDialogCopy,
  revisionActorLabel,
  revisionRowActions,
  revisionStateBadge,
  swatchesLabel,
} from './storefront-revision.ts'

const defaultConfig = { schema_version: 1, theme: {}, seo: {} }
const customConfig = {
  schema_version: 1,
  theme: { primary: '#1d5f8a' },
  seo: { title: 'Kajian Biru' },
}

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

test('isDefaultStorefrontConfig detects empty theme and SEO', () => {
  assert.equal(isDefaultStorefrontConfig(defaultConfig), true)
  assert.equal(
    isDefaultStorefrontConfig({ schema_version: 1, theme: {}, seo: { title: '   ' } }),
    true,
  )
  assert.equal(isDefaultStorefrontConfig(customConfig), false)
  assert.equal(
    isDefaultStorefrontConfig({ schema_version: 1, theme: {}, seo: { description: 'Halo' } }),
    false,
  )
})

test('liveRevisionStatus hides text while unknown and labels default revisions clearly', () => {
  assert.equal(liveRevisionStatus(null), null)
  assert.equal(
    liveRevisionStatus({ live_revision: 0, config: defaultConfig }),
    'Tampilan bawaan sedang tayang.',
  )
  assert.equal(
    liveRevisionStatus({ live_revision: 5, config: defaultConfig }),
    'Revisi #5 sedang tayang (tampilan bawaan).',
  )
  assert.equal(
    liveRevisionStatus({ live_revision: 28, config: customConfig }),
    'Revisi #28 sedang tayang.',
  )
})

test('canRestoreDefault requires publish permission, live > 0, and non-default live config', () => {
  assert.equal(canRestoreDefault(null, true), false)
  assert.equal(canRestoreDefault({ live_revision: 0, config: defaultConfig }, true), false)
  assert.equal(canRestoreDefault({ live_revision: 5, config: defaultConfig }, true), false)
  assert.equal(canRestoreDefault({ live_revision: 5, config: customConfig }, false), false)
  assert.equal(canRestoreDefault({ live_revision: 5, config: customConfig }, true), true)
})

test('restore request snapshots expected_live_revision when dialog opens', () => {
  assert.equal(createRestoreRequest(27, null), null)

  const snapshot = createRestoreRequest(27, 28)
  assert.deepEqual(snapshot, { revision: 27, expectedLiveRevision: 28 })
  assert.deepEqual(buildRollbackPayload(snapshot!), {
    revision: 27,
    expected_live_revision: 28,
  })
})

test('resolveRollbackError closes and invalidates on 409 only', () => {
  assert.deepEqual(resolveRollbackError({ response: { status: 409 } }, 'Konflik 409'), {
    kind: 'conflict',
    message: 'Konflik 409',
    shouldInvalidate: true,
    shouldCloseDialog: true,
  })
  assert.deepEqual(resolveRollbackError({ response: { status: 422 } }, 'Tema tidak valid'), {
    kind: 'error',
    message: 'Tema tidak valid',
    shouldInvalidate: false,
    shouldCloseDialog: false,
  })
  assert.deepEqual(resolveRollbackError(new Error('network'), 'Gagal jaringan'), {
    kind: 'error',
    message: 'Gagal jaringan',
    shouldInvalidate: false,
    shouldCloseDialog: false,
  })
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

test('storefrontQueries loads live revision independently and disables rollback retry', async () => {
  let rollbackCalls = 0
  const invalidated: unknown[] = []
  const stubClient = new QueryClient()
  stubClient.invalidateQueries = async (filters) => {
    invalidated.push(filters?.queryKey)
  }

  const globals = globalThis as {
    __eventinTestStorefrontClient?: QueryClient
    __eventinTestGet?: (rev: unknown) => Promise<unknown>
    __eventinTestRollback?: (body: unknown) => Promise<unknown>
    __eventinTestRevisions?: (params: unknown) => Promise<unknown>
  }
  globals.__eventinTestStorefrontClient = stubClient
  globals.__eventinTestGet = async (rev) => ({
    data: {
      data: {
        revision: rev === 'live' ? 5 : 0,
        live_revision: 5,
        draft_revision: 26,
        head_revision: 26,
        config: customConfig,
        resolved_theme: {},
        contrast: [],
      },
    },
  })
  globals.__eventinTestRollback = async () => {
    rollbackCalls += 1
    const err = new Error('Conflict') as Error & { response?: { status: number; data: unknown } }
    err.response = {
      status: 409,
      data: { message: 'Tampilan sudah berubah. Revisi terbaru 29; muat ulang, lalu coba lagi.' },
    }
    throw err
  }
  globals.__eventinTestRevisions = async () => ({
    data: { data: [], metadata: { next_before: null } },
  })

  const hooks = registerHooks({
    resolve(specifier, context, nextResolve) {
      if (specifier === '@/lib/providers/react-query') {
        return { url: 'eventin-test:sf-react-query-2', shortCircuit: true }
      }
      if (specifier === '../services/storefront') {
        return { url: 'eventin-test:sf-service-2', shortCircuit: true }
      }
      if (specifier === './access') {
        return { url: 'eventin-test:sf-access-2', shortCircuit: true }
      }
      return nextResolve(specifier, context)
    },
    load(url, context, nextLoad) {
      if (url === 'eventin-test:sf-react-query-2') {
        return {
          format: 'module',
          shortCircuit: true,
          source: 'export const getQueryClient = () => globalThis.__eventinTestStorefrontClient;',
        }
      }
      if (url === 'eventin-test:sf-service-2') {
        return {
          format: 'module',
          shortCircuit: true,
          source:
            'export const storefrontServices = { get: (r) => globalThis.__eventinTestGet(r), rollback: (b) => globalThis.__eventinTestRollback(b), revisions: (p) => globalThis.__eventinTestRevisions(p), preview: async () => ({ data: { data: { url: "/", expires_at: "" } } }) };',
        }
      }
      if (url === 'eventin-test:sf-access-2') {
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

    const liveView = await stubClient.fetchQuery(storefrontQueries.live)
    assert.equal(liveView.live_revision, 5)
    assert.deepEqual(storefrontQueries.live.queryKey, storefrontKeys.live)

    const mutation = stubClient.getMutationCache().build(stubClient, storefrontQueries.rollback)
    await assert.rejects(() => mutation.execute({ revision: 2, expected_live_revision: 5 }))
    assert.equal(rollbackCalls, 1)
    assert.deepEqual(invalidated, [])

    globals.__eventinTestRollback = async () => ({
      data: {
        data: {
          revision: 27,
          live_revision: 27,
          draft_revision: null,
          head_revision: 27,
          config: defaultConfig,
          resolved_theme: {},
          contrast: [],
        },
      },
    })
    const okMutation = stubClient.getMutationCache().build(stubClient, storefrontQueries.rollback)
    await okMutation.execute({ revision: 0, expected_live_revision: 5 })
    assert.deepEqual(invalidated, [storefrontKeys.all, ['admin-access']])

    const opts = storefrontQueries.revisions(10)
    assert.equal(opts.getNextPageParam({ items: [], next_before: 4 }, [], null, []), 4)
    assert.equal(opts.getNextPageParam({ items: [], next_before: null }, [], null, []), undefined)
  } finally {
    hooks.deregister()
    delete globals.__eventinTestStorefrontClient
    delete globals.__eventinTestGet
    delete globals.__eventinTestRollback
    delete globals.__eventinTestRevisions
  }
})

test('revision-history wires rollback payload through dialog snapshot helper', () => {
  const source = readFileSync(
    new URL('../components/storefront-admin/revision-history.tsx', import.meta.url),
    'utf8',
  )
  assert.ok(source.includes('createRestoreRequest(target, liveRevision)'))
  assert.ok(source.includes('buildRollbackPayload(snapshot)'))
  assert.ok(source.includes('resolveRollbackError(error, axiosErrorMessage(error))'))
  assert.equal(source.includes('expected_live_revision: liveRevision'), false)
})
