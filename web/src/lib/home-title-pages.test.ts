import assert from 'node:assert/strict'
import test from 'node:test'
import { createElement, type ComponentType } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'

import { resetHomeSeoTitleCache } from './home-title.ts'
import { importApp } from './test-utils/tsx-loader.ts'

type Profile = { app_name: string; name: string }
const globals = globalThis as {
  document?: unknown
  __eventinTestProfile?: Profile
  __eventinTestPreview?: unknown
}

const component = (...names: string[]) =>
  names.map((name) => `export const ${name} = ({ children }) => children ?? null;`).join('\n')

const STUBS: Record<string, string> = {
  '@tanstack/react-query':
    "export const useQuery = (options) => ({ isPending: true, data: options === 'organizer' ? globalThis.__eventinTestProfile : undefined });",
  '@/lib/api/queries/organizer':
    "export const organizerQueries = { detail: 'organizer' }; export const useOrganizer = () => globalThis.__eventinTestProfile ?? { app_name: 'Eventin', name: '' };",
  '@/lib/api/queries/public-events': "export const publicEventQueries = { list: 'events' };",
  '@/components/events/public/public-shell': component('PublicShell', 'LoadState'),
  '@/components/events/public/storefront/EventCard': component(
    'EventDate',
    'MetaItem',
    'StatusBadge',
  ),
  './storefront/EventGrid': component('EventGrid'),
  './storefront/NextEventPanel': component('NextEventNote', 'NextEventPanel', 'NextEventSkeleton'),
  './storefront/PastEvents': component('PastEvents'),
  './storefront/SeriesShelf': component('SeriesShelf'),
  './storefront/StorefrontFooter': component('StorefrontFooter'),
  './storefront/StorefrontHero': component('StorefrontHero'),
  './storefront/StorefrontToolbar': component('StorefrontToolbar'),
  './storefront/use-preview-state':
    "export const usePreviewState = () => globalThis.__eventinTestPreview ?? { status: 'idle' };",
}

const { Agenda } = await importApp<{ Agenda: ComponentType }>(
  'components/events/public/agenda-page.tsx',
  STUBS,
)
const { EmbedAgenda } = await importApp<{ EmbedAgenda: ComponentType }>(
  'components/events/public/embed-agenda.tsx',
  STUBS,
)

const PAGES = [
  { path: '/', Page: Agenda, ogUrl: 'https://eventin.test/' },
  { path: '/embed/agenda', Page: EmbedAgenda, ogUrl: null },
]

function tabTitle(
  Page: ComponentType,
  serverTitle: string,
  ogUrl: string | null,
  profile?: Profile,
) {
  const meta: Record<string, string | null> = {
    'og:title': serverTitle,
    'og:site_name': 'Kajian Uji',
    'og:url': ogUrl,
  }
  const querySelector = (selector: string) => {
    const content = meta[selector.match(/property="([^"]+)"/)?.[1] ?? '']
    return content ? { getAttribute: () => content } : null
  }
  resetHomeSeoTitleCache()
  globals.document = { querySelector }
  globals.__eventinTestProfile = profile
  try {
    return renderToStaticMarkup(createElement(Page)).match(/<title>([^<]*)<\/title>/)?.[1]
  } finally {
    delete globals.document
    delete globals.__eventinTestProfile
    resetHomeSeoTitleCache()
  }
}

for (const { path, Page, ogUrl } of PAGES) {
  test(`${path} keeps the server-rendered tab title before and after the profile loads`, () => {
    const profile = { app_name: 'Kajian Uji', name: 'Masjid Uji' }
    for (const serverTitle of ['Agenda acara · Kajian Uji', 'Judul SEO Uji']) {
      assert.equal(tabTitle(Page, serverTitle, ogUrl), serverTitle)
      assert.equal(tabTitle(Page, serverTitle, ogUrl, profile), serverTitle)
    }
  })
}

test('/ shows the previewed seo.title, or the fallback when the draft has none', () => {
  const homeTitle = () => tabTitle(Agenda, 'Judul SEO Uji', 'https://eventin.test/')
  try {
    globals.__eventinTestPreview = { status: 'active', seo: { title: 'Judul Draf' } }
    assert.equal(homeTitle(), 'Judul Draf')
    globals.__eventinTestPreview = { status: 'active', seo: {} }
    assert.equal(homeTitle(), 'Agenda acara · Kajian Uji')
  } finally {
    delete globals.__eventinTestPreview
  }
})
