import assert from 'node:assert/strict'
import test from 'node:test'
import { createElement, type ComponentType } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'

import { importApp } from './test-utils/tsx-loader.ts'

const { StorefrontHero } = await importApp<{ StorefrontHero: ComponentType<{ image: string }> }>(
  'components/events/public/storefront/StorefrontHero.tsx',
  {},
)

const classesOf = (html: string, tag: RegExp) => html.match(tag)?.[1]?.split(' ') ?? []

test('the hero picture never sets the height of the hero', () => {
  for (const image of ['/mosque.webp', '/api/v1/media/site/potret.jpg']) {
    const html = renderToStaticMarkup(createElement(StorefrontHero, { image }))
    // Out of the flow, so a portrait photo is cropped instead of stretching the row.
    const picture = classesOf(html, /<img[^>]* class="([^"]*)"/)
    for (const name of ['absolute', 'inset-0', 'size-full', 'object-cover']) {
      assert.ok(picture.includes(name), `${image}: img lacks ${name}`)
    }
    const frame = classesOf(html, /<div class="([^"]*)"><img/)
    for (const name of ['relative', 'aspect-[2/1]', 'md:aspect-auto', 'md:min-h-[27rem]']) {
      assert.ok(frame.includes(name), `${image}: frame lacks ${name}`)
    }
  }
})

test('a site without a picture renders no frame for it', () => {
  const html = renderToStaticMarkup(createElement(StorefrontHero, { image: '' }))
  assert.doesNotMatch(html, /<img|aspect-/)
})
