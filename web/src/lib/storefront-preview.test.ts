import assert from 'node:assert/strict'
import test from 'node:test'

import {
  PREVIEW_INVALID_MESSAGE,
  PREVIEW_STORAGE_KEY,
  PREVIEW_STYLE_ID,
  applyPreviewStyle,
  consumePreviewToken,
  createPreviewController,
  extractPreviewToken,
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

function createFakeDOM(initialTitle = 'Eventin') {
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
  existing.textContent = 'html .light-scope{--primary:#1c6b45;}'
  children.push(existing)

  const doc: PreviewDocumentLike = {
    title: initialTitle,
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

test('extractPreviewToken handles valid, missing, encoded and malformed fragments', () => {
  assert.deepEqual(extractPreviewToken(''), { found: false, token: null })
  assert.deepEqual(extractPreviewToken('#agenda'), { found: false, token: null })
  assert.deepEqual(extractPreviewToken('#preview='), { found: true, token: '' })
  assert.deepEqual(extractPreviewToken('#preview=%E0%A4%A'), { found: true, token: '' })
  assert.deepEqual(extractPreviewToken('#preview=abc.def'), { found: true, token: 'abc.def' })
  assert.deepEqual(extractPreviewToken('#preview=abc%2Edef'), { found: true, token: 'abc.def' })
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

test('applyPreviewStyle appends single style tag via textContent at end of head and removes when empty', () => {
  const { doc, children } = createFakeDOM()
  applyPreviewStyle(doc, 'html .light-scope{--primary:#1d5f8a;}')
  assert.equal(children.length, 2)
  assert.equal(children[1].id, PREVIEW_STYLE_ID)
  assert.equal(children[1].textContent, 'html .light-scope{--primary:#1d5f8a;}')

  // Updating moves and reuses the single style node.
  applyPreviewStyle(doc, 'html .light-scope{--primary:#265c4b;}')
  assert.equal(children.length, 2)
  assert.equal(children[1].textContent, 'html .light-scope{--primary:#265c4b;}')

  // Empty CSS removes only the preview tag, keeping the live tag untouched.
  applyPreviewStyle(doc, '')
  assert.equal(children.length, 1)
  assert.equal(children[0].id, 'live-theme')
})

test('controller keeps preview across navigation, isolates new tab, and clears on dismiss', async () => {
  const tabAStorage = createMemoryStorage()
  const tabADom = createFakeDOM('Agenda Acara')
  const tabANav = createFakeLocation('/#preview=tok_8.sig_8')
  let calls = 0

  const payload: StorefrontPreviewData = {
    revision: 8,
    css: 'html .light-scope{--primary:#1d5f8a;}',
    seo: { title: 'Pratinjau Kajian Biru' },
  }
  const tabA = createPreviewController({
    location: tabANav.location,
    history: tabANav.history,
    storage: tabAStorage,
    document: tabADom.doc,
    resolve: async (token) => {
      calls += 1
      assert.equal(token, 'tok_8.sig_8')
      return payload
    },
  })

  // Opening preview link strips fragment, stores token, injects CSS and title.
  const first = await tabA.sync()
  assert.deepEqual(first, { status: 'active', ...payload })
  assert.equal(tabANav.location.hash, '')
  assert.equal(tabADom.doc.title, 'Pratinjau Kajian Biru')
  assert.equal(tabADom.children.at(-1)?.id, PREVIEW_STYLE_ID)
  assert.equal(calls, 1)

  // Navigating to another page in the same tab keeps preview without re-fetching.
  tabANav.location.pathname = '/e/kajian-akbar'
  const afterNav = await tabA.sync()
  assert.deepEqual(afterNav, { status: 'active', ...payload })
  assert.equal(calls, 1)
  assert.equal(tabADom.children.at(-1)?.id, PREVIEW_STYLE_ID)

  // A new tab has its own sessionStorage and stays on live appearance.
  const tabBStorage = createMemoryStorage()
  const tabBDom = createFakeDOM('Agenda Acara')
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
  assert.equal(tabBDom.doc.title, 'Agenda Acara')

  // Dismissing clears token, preview style, and restores title.
  assert.deepEqual(tabA.dismiss(), { status: 'idle' })
  assert.deepEqual(tabAStorage.dump(), {})
  assert.equal(tabADom.doc.getElementById(PREVIEW_STYLE_ID), null)
  assert.equal(tabADom.doc.title, 'Agenda Acara')
})

test('controller deduplicates concurrent sync calls and handles invalid tokens cleanly', async () => {
  const storage = createMemoryStorage()
  const dom = createFakeDOM('Agenda Acara')
  const nav = createFakeLocation('/#preview=expired.tok')
  let calls = 0

  const controller = createPreviewController({
    location: nav.location,
    history: nav.history,
    storage,
    document: dom.doc,
    resolve: async () => {
      calls += 1
      await Promise.resolve()
      throw { response: { data: { message: PREVIEW_INVALID_MESSAGE } } }
    },
  })

  const [a, b] = await Promise.all([controller.sync(), controller.sync()])
  assert.equal(calls, 1)
  assert.deepEqual(a, { status: 'invalid', message: PREVIEW_INVALID_MESSAGE })
  assert.deepEqual(b, { status: 'invalid', message: PREVIEW_INVALID_MESSAGE })
  assert.equal(nav.location.hash, '')
  assert.deepEqual(storage.dump(), {})
  assert.equal(dom.doc.getElementById(PREVIEW_STYLE_ID), null)

  // Calling sync again preserves invalid banner (React StrictMode safety).
  assert.deepEqual(await controller.sync(), { status: 'invalid', message: PREVIEW_INVALID_MESSAGE })

  // Dismiss resets to idle.
  assert.deepEqual(controller.dismiss(), { status: 'idle' })
})

test('controller ignores empty #preview= fragment and stale responses after dismiss', async () => {
  const storage = createMemoryStorage()
  const dom = createFakeDOM('Agenda')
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
  resolveLater!({ revision: 9, css: 'html .light-scope{--primary:#1d5f8a;}', seo: {} })
  assert.deepEqual(await pending, { status: 'idle' })
  assert.equal(dom.doc.getElementById(PREVIEW_STYLE_ID), null)
})
