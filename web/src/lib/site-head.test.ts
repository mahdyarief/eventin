import assert from 'node:assert/strict'
import test from 'node:test'
import { createElement, type ComponentType, type ReactNode } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'

import { heroImage } from './hero-image.ts'
import { readHeadIdentity } from './site-head.ts'
import { importApp } from './test-utils/tsx-loader.ts'

const { default: SiteLogo } = await importApp<{
  default: ComponentType<{ className: string; alt?: string; children?: ReactNode }>
}>('components/block/common/site-logo.tsx', {
  '@/lib/api/queries/organizer': 'export const useOrganizer = () => globalThis.__siteProfile;',
})

function renderLogo(logoUrl: string, alt?: string) {
  const globals = globalThis as { __siteProfile?: unknown }
  globals.__siteProfile = { app_name: 'Kajian Uji', logo_url: logoUrl }
  try {
    return renderToStaticMarkup(
      createElement(SiteLogo, { className: 'h-11', alt }, createElement('b', null, 'bawaan')),
    )
  } finally {
    delete globals.__siteProfile
  }
}

const headWith = (tags: Record<string, string>) => ({
  querySelector: (selector: string) =>
    selector in tags ? { getAttribute: () => tags[selector] } : null,
})

test('the head identity follows the server-rendered tags', () => {
  const head = headWith({
    'meta[property="og:site_name"]': ' Kajian Uji ',
    'meta[name="site-logo"]': '/api/v1/media/site/a.png',
  })
  assert.deepEqual(readHeadIdentity(head), {
    app_name: 'Kajian Uji',
    logo_url: '/api/v1/media/site/a.png',
    hero_url: '',
    hero_hidden: false,
  })
  assert.deepEqual(readHeadIdentity(headWith({})), {
    app_name: '',
    logo_url: '',
    hero_url: '',
    hero_hidden: false,
  })
  const unnamed = headWith({ 'meta[property="og:site_name"]': 'Eventin' })
  assert.equal(readHeadIdentity(unnamed).app_name, '', 'the name from the build still applies')
})

test('the page picture is the default, the uploaded one, or none', () => {
  const pictureFor = (content: string) =>
    heroImage(readHeadIdentity(headWith({ 'meta[name="site-hero"]': content })))
  assert.equal(pictureFor(''), '/mosque.webp')
  assert.equal(pictureFor('/api/v1/media/site/b.jpg'), '/api/v1/media/site/b.jpg')
  assert.equal(pictureFor('none'), '')
})

test('without a logo the default mark is rendered unchanged', () => {
  assert.equal(renderLogo(''), '<b>bawaan</b>')
})

test('an uploaded logo replaces the default mark and is named after the site', () => {
  const html = renderLogo('/api/v1/media/site/a.png')
  assert.ok(html.includes('src="/api/v1/media/site/a.png"'))
  assert.ok(html.includes('alt="Kajian Uji"'))
  assert.ok(!html.includes('bawaan'))
  assert.ok(renderLogo('/a.png', '').includes('alt=""'), 'decorative beside a visible name')
})
