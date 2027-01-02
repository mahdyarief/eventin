import assert from 'node:assert/strict'
import test from 'node:test'
import { createElement, type ComponentType } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'

import { importApp } from './test-utils/tsx-loader.ts'

const SITE = "{ app_name: 'Masjid Uji', hero_url: '', hero_hidden: false }"
const none = (name: string) => `export const ${name} = () => null;`

const { PublicEventPage } = await importApp<{ PublicEventPage: ComponentType<{ slug: string }> }>(
  'components/events/public/public-event-page.tsx',
  {
    '@tanstack/react-query': `
      export const useQuery = () => ({ data: globalThis.testEvent });
      export const useMutation = () => ({ mutate() {} });`,
    '@tanstack/react-router': "export const useLocation = () => '';",
    '@/lib/api/queries/organizer': `export const useOrganizer = () => (${SITE});`,
    '@/lib/api/queries/public-events':
      'export const publicEventQueries = new Proxy({}, { get: () => () => ({}) });',
    // Ticket views load the sign-in code, which a page without a ticket never renders.
    './TicketPreview': `${none('TicketPreview')}${none('RequestError')}`,
    './ticket-view': none('TicketView'),
    './public-shell':
      'export const PublicShell = ({ children }) => children; export const LoadState = () => null;',
    './use-public-user': 'export const usePublicUser = () => null;',
    './EventFacts': "export const EventFacts = () => 'FACTS';",
    './EventDescription': none('EventDescription'),
    './EventExtraLinks': `${none('EventExtraLinks')}${none('EventSeriesLink')}`,
    './EventRundown': none('EventRundown'),
  },
)

function renderEvent(bannerURL: string) {
  const globals = globalThis as { testEvent?: unknown }
  // A cancelled event keeps the registration form out of this test.
  globals.testEvent = {
    slug: 'dauroh',
    title: 'Dauroh Uji',
    status: 'cancelled',
    banner_url: bannerURL,
  }
  return renderToStaticMarkup(createElement(PublicEventPage, { slug: 'dauroh' }))
}

test('an uploaded poster is shown whole, outside the title panel and before the facts', () => {
  const html = renderEvent('/api/v1/media/events/poster.jpg')
  const [beforePoster, poster] = html.split(/(?=<button)/)
  assert.match(beforePoster, /<h1[^>]*>Dauroh Uji<\/h1>/)
  assert.doesNotMatch(beforePoster, /<img/)
  assert.match(
    poster,
    /^<button[^>]*aria-haspopup="dialog"[^>]*><img[^>]*alt="Poster Dauroh Uji"[^>]*object-contain/,
  )
  assert.ok(poster.indexOf('FACTS') > poster.indexOf('<img'))
  assert.doesNotMatch(html, /object-cover|mosque\.webp/)
})

test('an event without a poster keeps the site picture behind its title', () => {
  const html = renderEvent('')
  assert.match(html, /min-h-52[^>]*sm:min-h-72[^>]*><img src="\/mosque\.webp" alt=""/)
  assert.doesNotMatch(html, /aria-haspopup|Perbesar/)
})
