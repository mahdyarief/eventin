import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { registerHooks } from 'node:module'
import test from 'node:test'
import { fileURLToPath } from 'node:url'
import ts from 'typescript'

type Effect = { run: () => () => void; deps: unknown[] }

const globals = globalThis as {
  __eventinTestEffects?: Effect[]
  __eventinTestSync?: () => void
  document?: unknown
  window?: unknown
}

const STUBS: Record<string, string> = {
  react:
    'export const useEffect = (run, deps) => globalThis.__eventinTestEffects.push({ run, deps });',
  'react/jsx-runtime': 'export const jsx = () => null; export const jsxs = () => null;',
  'lucide-react': 'export const AlertCircle = null; export const Eye = null;',
  '@tanstack/react-router':
    "export const useLocation = ({ select }) => select({ pathname: '/privasi' });",
  '@/components/ui/button': 'export const Button = null;',
  '@/lib/storefront-preview':
    'export const getBrowserPreviewController = () => ({ sync: async () => globalThis.__eventinTestSync() });',
  './use-preview-state': "export const usePreviewState = () => ({ status: 'idle' });",
}

test('PreviewBanner refreshes on navigation and when the tab becomes visible again', async () => {
  const hooks = registerHooks({
    resolve(specifier, context, nextResolve) {
      if (specifier in STUBS) {
        return { url: 'eventin-test:banner/' + specifier, shortCircuit: true }
      }
      return nextResolve(specifier, context)
    },
    load(url, context, nextLoad) {
      if (url.startsWith('eventin-test:banner/')) {
        const source = STUBS[url.slice('eventin-test:banner/'.length)]
        return { format: 'module', shortCircuit: true, source }
      }
      if (url.endsWith('/PreviewBanner.tsx')) {
        const source = ts.transpileModule(readFileSync(fileURLToPath(url), 'utf8'), {
          compilerOptions: {
            module: ts.ModuleKind.ESNext,
            target: ts.ScriptTarget.ES2022,
            jsx: ts.JsxEmit.ReactJSX,
          },
        }).outputText
        return { format: 'module', shortCircuit: true, source }
      }
      return nextLoad(url, context)
    },
  })

  const effects: Effect[] = []
  const fakeDocument = Object.assign(new EventTarget(), { visibilityState: 'hidden' })
  let syncs = 0
  globals.__eventinTestEffects = effects
  globals.__eventinTestSync = () => {
    syncs += 1
  }
  globals.document = fakeDocument
  globals.window = new EventTarget()

  try {
    const { PreviewBanner } =
      await import('../components/events/public/storefront/PreviewBanner.tsx')
    PreviewBanner()
    assert.equal(effects.length, 1)
    assert.deepEqual(effects[0].deps, ['/privasi'])

    const cleanup = effects[0].run()
    assert.equal(syncs, 1)
    fakeDocument.dispatchEvent(new Event('visibilitychange'))
    assert.equal(syncs, 1)
    fakeDocument.visibilityState = 'visible'
    fakeDocument.dispatchEvent(new Event('visibilitychange'))
    assert.equal(syncs, 2)
    cleanup()
    fakeDocument.dispatchEvent(new Event('visibilitychange'))
    assert.equal(syncs, 2)
  } finally {
    hooks.deregister()
    delete globals.__eventinTestEffects
    delete globals.__eventinTestSync
    delete globals.document
    delete globals.window
  }
})
