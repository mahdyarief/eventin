import assert from 'node:assert/strict'
import test from 'node:test'
import { createElement, type ComponentType } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'

import { hasStorefrontTheme } from './storefront-theme.ts'
import { importApp } from './test-utils/tsx-loader.ts'

const LIVE_THEME = 'html .light-scope{--primary:#1d5f8a;}'

const { default: LoginPage } = await importApp<{ default: ComponentType<{ admin?: boolean }> }>(
  'components/block/auth/login-page.tsx',
  {
    '@tanstack/react-router': 'export const Link = ({ children }) => children;',
    '@/components/block/common/loading-state': 'export const LoadingState = () => null;',
    '@/components/block/common/theme-toggle': "export default () => 'THEME_TOGGLE';",
    '@/lib/api/queries/organizer':
      "export const useOrganizer = () => ({ app_name: 'Eventin', name: 'Masjid Uji' });",
    './login-form': 'export default () => null;',
  },
)

const docWithStyles = (...styles: string[]) => ({
  querySelectorAll: () => styles.map((textContent) => ({ textContent })),
})

function renderLogin(admin: boolean, ...styles: string[]) {
  const globals = globalThis as { document?: unknown }
  globals.document = docWithStyles(...styles)
  try {
    return renderToStaticMarkup(createElement(LoginPage, { admin }))
  } finally {
    delete globals.document
  }
}

const mainClasses = (html: string) => html.match(/<main class="([^"]*)"/)?.[1].split(' ') ?? []

test('hasStorefrontTheme only recognises the rule injected for a storefront theme', () => {
  assert.equal(hasStorefrontTheme(docWithStyles()), false)
  assert.equal(hasStorefrontTheme(docWithStyles('.light-scope{--primary:#1c6b45}')), false)
  assert.equal(hasStorefrontTheme(docWithStyles('.other{}', LIVE_THEME)), true)
})

for (const admin of [true, false]) {
  const page = admin ? '/admin' : '/sign-in'

  test(`${page} puts the whole form in the storefront scope when a theme is live`, () => {
    const html = renderLogin(admin, LIVE_THEME)
    assert.ok(mainClasses(html).includes('light-scope'))
    assert.ok(mainClasses(html).includes('text-foreground'))
    assert.ok(mainClasses(html).includes('[color-scheme:light]'))
    assert.ok(!html.includes('THEME_TOGGLE'), 'a themed login has a single, light appearance')
  })

  test(`${page} keeps the app appearance and theme toggle without a live theme`, () => {
    const html = renderLogin(admin)
    assert.deepEqual(mainClasses(html), ['grid', 'min-h-svh', 'bg-background', 'lg:grid-cols-2'])
    assert.ok(html.includes('THEME_TOGGLE'))
  })
}
