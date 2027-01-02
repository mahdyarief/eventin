import assert from 'node:assert/strict'
import test from 'node:test'

import {
  PREVIEW_INVALID_MESSAGE,
  PREVIEW_RATE_LIMIT_MESSAGE,
  PREVIEW_STORAGE_KEY,
  PREVIEW_STYLE_ID,
  PREVIEW_TRANSIENT_MESSAGE,
  applyPreviewStyle,
  consumePreviewToken,
  createPreviewController,
  extractPreviewToken,
  parsePreviewTokenExpiryMs,
  type HistoryLike,
  type LocationLike,
  type PreviewDocumentLike,
  type StorageLike,
  type StorefrontPreviewData,
  type StyleElementLike,
} from './storefront-preview.ts'

function createMemoryStorage(): StorageLike & { dump: () => Record<string, string> } {
  const map = new Map<string, string>()
  return {
    getItem: (k) => map.get(k) ?? null,
    setItem: (k, v) => {
      map.set(k, v)
    },
    removeItem: (k) => {
      map.delete(k)
    },
    dump: () => Object.fromEntries(map.entries()),
  }
}

function createFakeDOM() {
  const children: StyleElementLike[] = []
  const makeEl = (): StyleElementLike => {
    const el: StyleElementLike = {
      id: '',
      textContent: null,
      remove: () => {
        const idx = children.indexOf(el)
        if (idx >= 0) children.splice(idx, 1)
      },
    }
    return el
  }
  const existing = makeEl()
  existing.id = 'live-theme'
  existing.textContent = 'html .light-scope{--primary:#8a1d3c;}'
  children.push(existing)

  const doc: PreviewDocumentLike = {
    head: {
      appendChild: (el) => {
        const idx = children.indexOf(el)
        if (idx >= 0) children.splice(idx, 1)
        children.push(el)
        return el
      },
    },
    getElementById: (id) => children.find((c) => c.id === id) ?? null,
    createElement: () => makeEl(),
  }
  return { doc, children }
}

function createFakeLocation(href: string): {
  location: LocationLike
  history: HistoryLike
  urls: string[]
} {
  const parsed = new URL(href, 'https://eventin.test')
  const location: LocationLike = {
    hash: parsed.hash,
    pathname: parsed.pathname,
    search: parsed.search,
  }
  const urls: string[] = []
  const history: HistoryLike = {
    replaceState: (_data, _unused, url) => {
      const next = String(url ?? '')
      urls.push(next)
      const u = new URL(next, 'https://eventin.test')
      location.pathname = u.pathname
      location.search = u.search
      location.hash = u.hash
    },
  }
  return { location, history, urls }
}

function makeSignedShapeToken(revision: number, expiresMs: number): string {
  const buf = new ArrayBuffer(20)
  const view = new DataView(buf)
  view.setBigUint64(0, BigInt(revision), false)
  const sec = Math.floor(expiresMs / 1000)
  const nsec = (expiresMs % 1000) * 1_000_000
  view.setBigInt64(8, BigInt(sec), false)
  view.setUint32(16, nsec, false)
  const b64 = Buffer.from(buf).toString('base64url')
  return `${b64}.sig_placeholder`
}

function createFakeClock(startMs = 1_700_000_000_000) {
  let current = startMs
  let nextId = 1
  const timers = new Map<number, { fireAt: number; fn: () => void }>()
  return {
    now: () => current,
    setTimer: (fn: () => void, ms: number) => {
      const id = nextId++
      timers.set(id, { fireAt: current + ms, fn })
      return id as unknown as ReturnType<typeof setTimeout>
    },
    clearTimer: (handle: ReturnType<typeof setTimeout>) => {
      timers.delete(handle as unknown as number)
    },
    advanceBy: (ms: number) => {
      current += ms
      for (const [id, t] of [...timers.entries()]) {
        if (t.fireAt <= current) {
          timers.delete(id)
          t.fn()
        }
      }
    },
    pendingCount: () => timers.size,
  }
}

test('extractPreviewToken handles valid, missing, encoded and malformed fragments', () => {
  assert.deepEqual(extractPreviewToken(''), { found: false, token: null })
  assert.deepEqual(extractPreviewToken('#agenda'), { found: false, token: null })
  assert.deepEqual(extractPreviewToken('#preview='), { found: true, token: '' })
  assert.deepEqual(extractPreviewToken('#preview=%E0%A4%A'), { found: true, token: '' })
  assert.deepEqual(extractPreviewToken('#preview=abc.def'), { found: true, token: 'abc.def' })
  assert.deepEqual(extractPreviewToken('#preview=abc%2Edef'), { found: true, token: 'abc.def' })
})

test('parsePreviewTokenExpiryMs reads valid payload expiry and rejects malformed tokens', () => {
  const expMs = 1_800_000_123_456
  assert.equal(parsePreviewTokenExpiryMs(makeSignedShapeToken(3, expMs)), expMs)
  assert.equal(parsePreviewTokenExpiryMs('not-a-token'), null)
  assert.equal(parsePreviewTokenExpiryMs('a.b.c'), null)
  assert.equal(parsePreviewTokenExpiryMs('short.sig'), null)
})

test('consumePreviewToken strips fragment immediately and stores token in sessionStorage', () => {
  const storage = createMemoryStorage()
  const nav = createFakeLocation('/e/kajian?ref=wa#preview=tok_1.sig_1')

  const result = consumePreviewToken(nav.location, nav.history, storage)
  assert.deepEqual(result, { token: 'tok_1.sig_1', fromFragment: true })
  assert.equal(nav.location.hash, '')
  assert.deepEqual(nav.urls, ['/e/kajian?ref=wa'])
  assert.deepEqual(storage.dump(), { [PREVIEW_STORAGE_KEY]: 'tok_1.sig_1' })
})

test('applyPreviewStyle overrides live style with full default stylesheet and removes cleanly', () => {
  const { doc, children } = createFakeDOM()
  const defaultCSS = 'html .light-scope{--primary:#1c6b45;}'
  applyPreviewStyle(doc, defaultCSS)
  assert.equal(children.length, 2)
  assert.equal(children[1].id, PREVIEW_STYLE_ID)
  assert.equal(children[1].textContent, defaultCSS)

  applyPreviewStyle(doc, 'html .light-scope{--primary:#265c4b;}')
  assert.equal(children.length, 2)
  assert.equal(children[1].textContent, 'html .light-scope{--primary:#265c4b;}')

  applyPreviewStyle(doc, '')
  assert.equal(children.length, 1)
  assert.equal(children[0].id, 'live-theme')
})

test('controller refreshes banner state on navigation, exposes seo for React title, isolates tabs, and clears on dismiss', async () => {
  const tabAStorage = createMemoryStorage()
  const tabADom = createFakeDOM()
  const tabANav = createFakeLocation('/#preview=tok_8.sig_8')
  let calls = 0
  let currentState: StorefrontPreviewData['state'] = 'draft'

  const payload = (): StorefrontPreviewData => ({
    revision: 8,
    state: currentState,
    css: 'html .light-scope{--primary:#1d5f8a;}',
    seo: { title: 'Pratinjau Kajian Biru' },
  })
  const tabA = createPreviewController({
    location: tabANav.location,
    history: tabANav.history,
    storage: tabAStorage,
    document: tabADom.doc,
    resolve: async (token) => {
      calls += 1
      assert.equal(token, 'tok_8.sig_8')
      return payload()
    },
  })

  let notifications = 0
  const unsub = tabA.subscribe(() => {
    notifications += 1
  })

  const first = await tabA.sync()
  assert.deepEqual(first, {
    status: 'active',
    revision: 8,
    revisionState: 'draft',
    css: payload().css,
    seo: payload().seo,
  })
  assert.equal(tabANav.location.hash, '')
  assert.equal(tabADom.children.at(-1)?.id, PREVIEW_STYLE_ID)
  assert.equal(calls, 1)

  // Moving to /privasi refreshes preview state so a newly published revision flips the banner to live.
  currentState = 'live'
  tabANav.location.pathname = '/privasi'
  const afterNav = await tabA.sync()
  assert.equal(afterNav.status, 'active')
  if (afterNav.status === 'active') {
    assert.equal(afterNav.revisionState, 'live')
  }
  assert.equal(calls, 2)
  assert.ok(notifications >= 2)
  assert.equal(tabADom.children.at(-1)?.id, PREVIEW_STYLE_ID)

  // A new tab has its own sessionStorage and stays on live appearance.
  const tabBStorage = createMemoryStorage()
  const tabBDom = createFakeDOM()
  const tabBNav = createFakeLocation('/')
  const tabB = createPreviewController({
    location: tabBNav.location,
    history: tabBNav.history,
    storage: tabBStorage,
    document: tabBDom.doc,
    resolve: async () => {
      throw new Error('new tab must not request preview')
    },
  })
  assert.deepEqual(await tabB.sync(), { status: 'idle' })
  assert.equal(tabBDom.doc.getElementById(PREVIEW_STYLE_ID), null)

  // Dismissing clears token and preview style.
  assert.deepEqual(tabA.dismiss(), { status: 'idle' })
  assert.deepEqual(tabAStorage.dump(), {})
  assert.equal(tabADom.doc.getElementById(PREVIEW_STYLE_ID), null)
  unsub()
})

test('controller purges expired tokens from sessionStorage without reloading (active and 5xx)', async () => {
  const clock = createFakeClock()
  const tok = makeSignedShapeToken(4, clock.now() + 5_000)

  // Active preview expires while tab sits idle.
  const activeStorage = createMemoryStorage()
  const activeDom = createFakeDOM()
  const activeNav = createFakeLocation(`/#preview=${tok}`)
  const activeCtrl = createPreviewController({
    location: activeNav.location,
    history: activeNav.history,
    storage: activeStorage,
    document: activeDom.doc,
    now: clock.now,
    setTimer: clock.setTimer,
    clearTimer: clock.clearTimer,
    resolve: async () => ({
      revision: 4,
      state: 'draft',
      css: 'html .light-scope{--primary:#1d5f8a;}',
      seo: {},
    }),
  })
  await activeCtrl.sync()
  assert.deepEqual(activeStorage.dump(), { [PREVIEW_STORAGE_KEY]: tok })
  clock.advanceBy(4_999)
  assert.deepEqual(activeStorage.dump(), { [PREVIEW_STORAGE_KEY]: tok })
  clock.advanceBy(1)
  assert.deepEqual(activeStorage.dump(), {})
  assert.equal(activeDom.doc.getElementById(PREVIEW_STYLE_ID), null)
  assert.deepEqual(activeCtrl.getSnapshot(), {
    status: 'invalid',
    message: PREVIEW_INVALID_MESSAGE,
  })

  // 500 keeps token temporarily, then expiry timer removes it without reload.
  const errStorage = createMemoryStorage()
  const errDom = createFakeDOM()
  const errNav = createFakeLocation(`/#preview=${tok}`)
  const errCtrl = createPreviewController({
    location: errNav.location,
    history: errNav.history,
    storage: errStorage,
    document: errDom.doc,
    now: clock.now,
    setTimer: clock.setTimer,
    clearTimer: clock.clearTimer,
    resolve: async () => {
      throw new Error('must not call already expired token')
    },
  })
  assert.deepEqual(await errCtrl.sync(), { status: 'invalid', message: PREVIEW_INVALID_MESSAGE })
  assert.deepEqual(errStorage.dump(), {})

  const tok2 = makeSignedShapeToken(5, clock.now() + 5_000)
  const nav500 = createFakeLocation(`/#preview=${tok2}`)
  const ctrl500 = createPreviewController({
    location: nav500.location,
    history: nav500.history,
    storage: errStorage,
    document: errDom.doc,
    now: clock.now,
    setTimer: clock.setTimer,
    clearTimer: clock.clearTimer,
    resolve: async () => {
      throw { response: { status: 500, data: { message: 'boom' } } }
    },
  })
  assert.deepEqual(await ctrl500.sync(), { status: 'invalid', message: PREVIEW_TRANSIENT_MESSAGE })
  assert.deepEqual(errStorage.dump(), { [PREVIEW_STORAGE_KEY]: tok2 })
  clock.advanceBy(5_000)
  assert.deepEqual(errStorage.dump(), {})
  assert.deepEqual(ctrl500.getSnapshot(), { status: 'invalid', message: PREVIEW_INVALID_MESSAGE })
  assert.equal(clock.pendingCount(), 0)
})

test('controller removes token on 404 but preserves it on 5xx, network or 429 errors', async () => {
  const storage404 = createMemoryStorage()
  const dom404 = createFakeDOM()
  const nav404 = createFakeLocation('/#preview=expired.tok')
  const c404 = createPreviewController({
    location: nav404.location,
    history: nav404.history,
    storage: storage404,
    document: dom404.doc,
    resolve: async () => {
      throw { response: { status: 404, data: { message: PREVIEW_INVALID_MESSAGE } } }
    },
  })
  const [a, b] = await Promise.all([c404.sync(), c404.sync()])
  assert.deepEqual(a, { status: 'invalid', message: PREVIEW_INVALID_MESSAGE })
  assert.deepEqual(b, { status: 'invalid', message: PREVIEW_INVALID_MESSAGE })
  assert.deepEqual(storage404.dump(), {})
  assert.deepEqual(await c404.sync(), { status: 'invalid', message: PREVIEW_INVALID_MESSAGE })

  const domNet = createFakeDOM()
  for (const status of [500, 503]) {
    const storage5xx = createMemoryStorage()
    const nav5xx = createFakeLocation('/#preview=good.tok')
    const c5xx = createPreviewController({
      location: nav5xx.location,
      history: nav5xx.history,
      storage: storage5xx,
      document: domNet.doc,
      resolve: async () => {
        throw { response: { status, data: { message: 'Server error' } } }
      },
    })
    assert.deepEqual(await c5xx.sync(), { status: 'invalid', message: PREVIEW_TRANSIENT_MESSAGE })
    assert.deepEqual(storage5xx.dump(), { [PREVIEW_STORAGE_KEY]: 'good.tok' })
  }

  const storageNet = createMemoryStorage()
  const navNet = createFakeLocation('/#preview=good.tok')
  const cNet = createPreviewController({
    location: navNet.location,
    history: navNet.history,
    storage: storageNet,
    document: domNet.doc,
    resolve: async () => {
      throw new Error('offline')
    },
  })
  assert.deepEqual(await cNet.sync(), { status: 'invalid', message: PREVIEW_TRANSIENT_MESSAGE })
  assert.deepEqual(storageNet.dump(), { [PREVIEW_STORAGE_KEY]: 'good.tok' })

  const storage429 = createMemoryStorage()
  const nav429 = createFakeLocation('/#preview=good.tok')
  const c429 = createPreviewController({
    location: nav429.location,
    history: nav429.history,
    storage: storage429,
    document: domNet.doc,
    resolve: async () => {
      throw { response: { status: 429, data: { message: 'Too Many Requests' } } }
    },
  })
  assert.deepEqual(await c429.sync(), { status: 'invalid', message: PREVIEW_RATE_LIMIT_MESSAGE })
  assert.deepEqual(storage429.dump(), { [PREVIEW_STORAGE_KEY]: 'good.tok' })
})

test('controller keeps the visible preview when a background refresh hits 5xx', async () => {
  const storage = createMemoryStorage()
  const dom = createFakeDOM()
  const nav = createFakeLocation('/#preview=good.tok')
  let failing = false
  const controller = createPreviewController({
    location: nav.location,
    history: nav.history,
    storage,
    document: dom.doc,
    resolve: async () => {
      if (failing) throw { response: { status: 503 } }
      return { revision: 3, state: 'draft', css: ':root{}', seo: {} }
    },
  })
  const shown = await controller.sync()
  assert.equal(shown.status, 'active')
  failing = true
  assert.deepEqual(await controller.sync(), shown)
  assert.ok(dom.doc.getElementById(PREVIEW_STYLE_ID))
})

test('controller ignores empty #preview= fragment and stale responses after dismiss', async () => {
  const storage = createMemoryStorage()
  const dom = createFakeDOM()
  const nav = createFakeLocation('/#preview=')
  const empty = createPreviewController({
    location: nav.location,
    history: nav.history,
    storage,
    document: dom.doc,
    resolve: async () => {
      throw new Error('must not call resolve for empty fragment')
    },
  })
  assert.deepEqual(await empty.sync(), { status: 'invalid', message: PREVIEW_INVALID_MESSAGE })
  assert.equal(nav.location.hash, '')

  let resolveLater: ((v: StorefrontPreviewData) => void) | null = null
  const nav2 = createFakeLocation('/#preview=late.tok')
  const late = createPreviewController({
    location: nav2.location,
    history: nav2.history,
    storage,
    document: dom.doc,
    resolve: () =>
      new Promise((resolve) => {
        resolveLater = resolve
      }),
  })
  const pending = late.sync()
  assert.deepEqual(late.dismiss(), { status: 'idle' })
  resolveLater!({
    revision: 9,
    state: 'history',
    css: 'html .light-scope{--primary:#1d5f8a;}',
    seo: {},
  })
  assert.deepEqual(await pending, { status: 'idle' })
  assert.equal(dom.doc.getElementById(PREVIEW_STYLE_ID), null)
})
