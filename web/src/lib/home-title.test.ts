import assert from 'node:assert/strict'
import test from 'node:test'

import {
  extractHomeSeoTitle,
  getKnownHomeSeoTitle,
  resetHomeSeoTitleCache,
  resolveHomeTitle,
  setKnownHomeSeoTitle,
} from './home-title.ts'

function fakeDoc(meta: Record<string, string>) {
  return {
    querySelector(selector: string) {
      const match = selector.match(/^meta\[property="([^"]+)"\]$/)
      const key = match?.[1]
      if (!key || !(key in meta)) return null
      return {
        getAttribute: (name: string) => (name === 'content' ? meta[key] : null),
      }
    },
  }
}

test('extractHomeSeoTitle returns custom seo.title only for home og:url', () => {
  const homeWithSeo = fakeDoc({
    'og:url': 'https://eventin.test/',
    'og:site_name': 'Eventin',
    'og:title': 'Judul SEO Uji',
  })
  assert.equal(extractHomeSeoTitle(homeWithSeo), 'Judul SEO Uji')

  const eventPage = fakeDoc({
    'og:url': 'https://eventin.test/e/kajian',
    'og:site_name': 'Eventin',
    'og:title': 'Kajian Akbar · Eventin',
  })
  assert.equal(extractHomeSeoTitle(eventPage), null)

  const noUrl = fakeDoc({
    'og:site_name': 'Eventin',
    'og:title': 'Eventin',
  })
  assert.equal(extractHomeSeoTitle(noUrl), null)

  const invalidUrl = fakeDoc({
    'og:url': 'not a url',
    'og:title': 'Judul SEO Uji',
  })
  assert.equal(extractHomeSeoTitle(invalidUrl), null)
})

test('extractHomeSeoTitle returns empty string when server rendered default fallback title', () => {
  const homeFallback = fakeDoc({
    'og:url': 'https://eventin.test/',
    'og:site_name': 'Eventin',
    'og:title': 'Agenda acara · Eventin',
  })
  assert.equal(extractHomeSeoTitle(homeFallback), '')
})

test('resolveHomeTitle prefers seo.title and otherwise tracks current profile name', () => {
  assert.equal(resolveHomeTitle('Judul SEO Uji', 'Aplikasi Baru'), 'Judul SEO Uji')
  assert.equal(resolveHomeTitle('', 'Aplikasi Baru'), 'Agenda acara · Aplikasi Baru')
  assert.equal(resolveHomeTitle('   ', 'Masjid Al-Falah'), 'Agenda acara · Masjid Al-Falah')
  assert.equal(resolveHomeTitle(null, 'Eventin'), 'Agenda acara · Eventin')
})

test('setKnownHomeSeoTitle overrides and clears cached seo.title across navigation', () => {
  resetHomeSeoTitleCache()
  setKnownHomeSeoTitle('Kajian Biru')
  assert.equal(getKnownHomeSeoTitle(), 'Kajian Biru')
  assert.equal(resolveHomeTitle(getKnownHomeSeoTitle(), 'Eventin'), 'Kajian Biru')

  setKnownHomeSeoTitle('')
  assert.equal(getKnownHomeSeoTitle(), '')
  assert.equal(
    resolveHomeTitle(getKnownHomeSeoTitle(), 'Aplikasi Baru'),
    'Agenda acara · Aplikasi Baru',
  )
  resetHomeSeoTitleCache()
})
