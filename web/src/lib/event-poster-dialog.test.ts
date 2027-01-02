import assert from 'node:assert/strict'
import test from 'node:test'
import { createElement, type ComponentType } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'

import { importApp } from './test-utils/tsx-loader.ts'

// Stub modules cannot import packages, so they take createElement from here.
Object.assign(globalThis, { createElement })

// The real dialog renders in a portal, which static markup leaves out.
const { EventPoster } = await importApp<{
  EventPoster: ComponentType<{ src: string; eventTitle: string }>
}>('components/events/public/EventPoster.tsx', {
  '@/components/ui/dialog': `
    const pass = ({ children }) => children;
    export const Dialog = pass, DialogTrigger = pass, DialogClose = pass;
    export const DialogHeader = ({ children, className }) => createElement('header', { className }, children);
    export const DialogTitle = ({ children }) => createElement('h2', null, children);
    export const DialogContent = ({ children, className, showCloseButton = true }) =>
      createElement('dialog', { className }, children, showCloseButton && 'SHARED_CLOSE');`,
})

const html = renderToStaticMarkup(
  createElement(EventPoster, { src: '/poster.jpg', eventTitle: 'Dauroh Uji' }),
)
const dialog = html.slice(html.indexOf('<dialog'))
const classesOf = (tag: RegExp) => dialog.match(tag)?.[1]?.split(' ') ?? []

test('the dialog shows the whole picture under its title', () => {
  assert.match(dialog, /<h2>Poster Dauroh Uji<\/h2>/)
  assert.match(dialog, /<img src="\/poster\.jpg" alt="Poster Dauroh Uji"/)
  const picture = classesOf(/<img[^>]* class="([^"]*)"/)
  for (const name of ['h-auto', 'w-auto', 'max-w-full', 'max-h-[calc(100dvh-8rem)]']) {
    assert.ok(picture.includes(name), `picture lacks ${name}`)
  }
})

test('the only close button is 44px and the header leaves room for it', () => {
  assert.doesNotMatch(dialog, /SHARED_CLOSE/)
  assert.match(dialog, /<button.*Tutup/)
  assert.ok(classesOf(/<button[^>]* class="([^"]*)"/).includes('size-11'))
  const header = classesOf(/<header class="([^"]*)"/)
  for (const name of ['min-h-11', 'pr-14']) assert.ok(header.includes(name), `header lacks ${name}`)
})

test('a tiny or very tall picture cannot squeeze the title', () => {
  assert.ok(classesOf(/<dialog class="([^"]*)"/).includes('min-w-[min(20rem,calc(100%-1rem))]'))
})
