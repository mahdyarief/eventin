import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { registerHooks } from 'node:module'
import test from 'node:test'
import { fileURLToPath } from 'node:url'
import ts from 'typescript'

type RedirectError = { __redirect: true; to: string; replace?: boolean }
type GuardUser = {
  is_superuser: boolean
  can_manage: boolean
  permissions: string[]
}

const globals = globalThis as {
  __eventinTestUser?: GuardUser
  __eventinTestRequireSession?: (admin?: boolean, pathname?: string) => Promise<unknown>
}

function isRedirect(err: unknown): err is RedirectError {
  return typeof err === 'object' && err !== null && (err as RedirectError).__redirect === true
}

test('requireSession enforces storefront-only redirects from handler.ts', async () => {
  const hooks = registerHooks({
    resolve(specifier, context, nextResolve) {
      const stubs: Record<string, string> = {
        '@tanstack/react-router': 'eventin-test:guard-router',
        '../api/queries': 'eventin-test:guard-queries',
        '../providers/react-query': 'eventin-test:guard-rq',
        './token-storage': 'eventin-test:guard-tokens',
        '../permissions': new URL('./permissions.ts', import.meta.url).href,
      }
      if (specifier in stubs) return { url: stubs[specifier], shortCircuit: true }
      return nextResolve(specifier, context)
    },
    load(url, context, nextLoad) {
      if (url === 'eventin-test:guard-router') {
        return {
          format: 'module',
          shortCircuit: true,
          source: 'export const redirect = (opts) => ({ __redirect: true, ...opts });',
        }
      }
      if (url === 'eventin-test:guard-queries') {
        return {
          format: 'module',
          shortCircuit: true,
          source: "export const queries = { auth: { profile: () => ({ queryKey: ['me'] }) } };",
        }
      }
      if (url === 'eventin-test:guard-rq') {
        return {
          format: 'module',
          shortCircuit: true,
          source:
            'export const getQueryClient = () => ({ ensureQueryData: async () => ({ data: globalThis.__eventinTestUser }) });',
        }
      }
      if (url === 'eventin-test:guard-tokens') {
        return {
          format: 'module',
          shortCircuit: true,
          source:
            "export const getStoredAccessToken = () => 'tok'; export const getStoredRefreshToken = () => null;",
        }
      }
      return nextLoad(url, context)
    },
  })

  try {
    const { requireSession, redirectIfAuthenticated } = await import('./auth/handler.ts')

    globals.__eventinTestUser = {
      is_superuser: false,
      can_manage: false,
      permissions: ['storefront.edit'],
    }
    await assert.rejects(
      () => requireSession(true, '/dashboard'),
      (err) => isRedirect(err) && err.to === '/settings' && err.replace === true,
    )
    await assert.rejects(
      () => requireSession(true, '/system/docs'),
      (err) => isRedirect(err) && err.to === '/settings' && err.replace === true,
    )
    const allowed = await requireSession(true, '/settings')
    assert.deepEqual(allowed.user, globals.__eventinTestUser)

    await assert.rejects(
      () => redirectIfAuthenticated(true),
      (err) => isRedirect(err) && err.to === '/settings' && err.replace === true,
    )
    await assert.rejects(
      () => redirectIfAuthenticated(false),
      (err) => isRedirect(err) && err.to === '/member' && err.replace === true,
    )
  } finally {
    hooks.deregister()
    delete globals.__eventinTestUser
  }
})

test('app layout route passes location.pathname to requireSession', async () => {
  const calls: Array<{ admin: boolean | undefined; pathname: string | undefined }> = []
  globals.__eventinTestRequireSession = async (admin, pathname) => {
    calls.push({ admin, pathname })
  }

  const hooks = registerHooks({
    resolve(specifier, context, nextResolve) {
      const stubs: Record<string, string> = {
        '@tanstack/react-router': 'eventin-test:route-router',
        '@/components/layout/sidebar/layout': 'eventin-test:route-sidebar-layout',
        '@/lib/auth/handler': 'eventin-test:route-handler',
      }
      if (specifier in stubs) return { url: stubs[specifier], shortCircuit: true }
      return nextResolve(specifier, context)
    },
    load(url, context, nextLoad) {
      if (url.endsWith('/routes/(app)/route.tsx')) {
        const raw = readFileSync(fileURLToPath(url), 'utf8')
        const transpiled = ts.transpileModule(raw, {
          compilerOptions: {
            module: ts.ModuleKind.ESNext,
            target: ts.ScriptTarget.ES2022,
            jsx: ts.JsxEmit.ReactJSX,
          },
          fileName: url,
        }).outputText
        return {
          format: 'module',
          shortCircuit: true,
          source: transpiled,
        }
      }
      if (url === 'eventin-test:route-router') {
        return {
          format: 'module',
          shortCircuit: true,
          source:
            'export const createFileRoute = () => (options) => ({ options }); export const Outlet = () => null;',
        }
      }
      if (url === 'eventin-test:route-sidebar-layout') {
        return {
          format: 'module',
          shortCircuit: true,
          source: 'export default function SidebarLayout() { return null; }',
        }
      }
      if (url === 'eventin-test:route-handler') {
        return {
          format: 'module',
          shortCircuit: true,
          source:
            'export const requireSession = (admin, pathname) => globalThis.__eventinTestRequireSession(admin, pathname);',
        }
      }
      return nextLoad(url, context)
    },
  })

  try {
    const routeModule = await import('../routes/(app)/route.tsx')
    const route = routeModule.Route as unknown as {
      options: { beforeLoad: (ctx: { location: { pathname: string } }) => Promise<void> }
    }
    await route.options.beforeLoad({ location: { pathname: '/system/access' } })
    await route.options.beforeLoad({ location: { pathname: '/settings' } })
    assert.deepEqual(calls, [
      { admin: true, pathname: '/system/access' },
      { admin: true, pathname: '/settings' },
    ])
  } finally {
    hooks.deregister()
    delete globals.__eventinTestRequireSession
  }
})

test('getSidebarMenu exposes only /settings and / for storefront-only accounts', async () => {
  const hooks = registerHooks({
    resolve(specifier, context, nextResolve) {
      const stubs: Record<string, string> = {
        'lucide-react': 'eventin-test:menu-icons',
        '@/lib/constants/permissions': new URL('./constants/permissions.ts', import.meta.url).href,
        '@/lib/permissions': new URL('./permissions.ts', import.meta.url).href,
      }
      if (specifier in stubs) return { url: stubs[specifier], shortCircuit: true }
      if (specifier === './constants/permissions.ts') {
        return {
          url: new URL('./constants/permissions.ts', import.meta.url).href,
          shortCircuit: true,
        }
      }
      return nextResolve(specifier, context)
    },
    load(url, context, nextLoad) {
      if (url === 'eventin-test:menu-icons') {
        const names = [
          'Award',
          'Book',
          'CalendarDays',
          'Globe',
          'LayoutGrid',
          'Mail',
          'MapPin',
          'Mic',
          'Settings',
          'ShieldCheck',
          'Users',
        ]
        return {
          format: 'module',
          shortCircuit: true,
          source: names.map((n) => `export const ${n} = () => null;`).join('\n'),
        }
      }
      return nextLoad(url, context)
    },
  })

  try {
    const { getSidebarMenu } = await import('../data/sidebar-menu.ts')
    const urlsFor = (user: GuardUser) =>
      getSidebarMenu(user)
        .groups.flatMap((g) => g.items.map((item) => item.url))
        .sort()

    for (const permissions of [
      ['storefront.edit'],
      ['storefront.publish'],
      ['storefront.edit', 'storefront.publish'],
    ]) {
      assert.deepEqual(urlsFor({ is_superuser: false, can_manage: false, permissions }), [
        '/',
        '/settings',
      ])
    }

    const managerUrls = urlsFor({
      is_superuser: false,
      can_manage: true,
      permissions: ['events.view'],
    })
    assert.ok(managerUrls.includes('/dashboard'))
    assert.ok(managerUrls.includes('/system/docs'))
    assert.ok(!managerUrls.includes('/settings'))
  } finally {
    hooks.deregister()
  }
})
