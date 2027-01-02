import assert from 'node:assert/strict'
import test from 'node:test'
import { createElement, type ComponentType, type ReactElement } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'

import { importApp } from './test-utils/tsx-loader.ts'

const globals = globalThis as {
  testEvent?: unknown
  testHash?: string
  window?: unknown
}

const none = (...names: string[]) =>
  names.map((name) => `export const ${name} = () => null;`).join('')

const { PublicEventPage } = await importApp<{ PublicEventPage: ComponentType<{ slug: string }> }>(
  'components/events/public/public-event-page.tsx',
  {
    '@tanstack/react-query': `
      export const useQuery = () => ({ data: globalThis.testEvent });
      export const useMutation = () => ({ mutate() {} });`,
    '@tanstack/react-router': 'export const useLocation = () => globalThis.testHash;',
    '@/lib/api/queries/organizer':
      "export const useOrganizer = () => ({ app_name: 'Uji', hero_url: '', hero_hidden: false });",
    '@/lib/api/queries/public-events':
      'export const publicEventQueries = new Proxy({}, { get: () => () => ({}) });',
    './TicketPreview': none('TicketPreview', 'RequestError'),
    './ticket-view': none('TicketView'),
    './WaitlistClaimView': none('WaitlistClaimView'),
    './public-shell':
      'export const PublicShell = ({ children }) => children; export const LoadState = () => null;',
    './use-public-user': 'export const usePublicUser = () => null;',
    './EventFacts': none('EventFacts'),
    './EventDescription': none('EventDescription'),
    './EventExtraLinks': none('EventExtraLinks', 'EventSeriesLink'),
    './EventRundown': none('EventRundown'),
    './EventPoster': "export const EventPoster = () => 'POSTER';",
    './SessionAreaSelector': none('SessionAreaSelector'),
    './InviteCodeField': none('InviteCodeField'),
  },
)

// It has no hooks, so calling it gives the button and its handler.
const { SignupJump } = await importApp<{
  SignupJump: (props: object) => ReactElement<{ type: string; onClick: () => void }>
}>('components/events/public/SignupJump.tsx', {})

const DAY = 86_400_000
const fromNow = (days: number) => new Date(Date.now() + days * DAY).toISOString()
const OPEN = {
  slug: 'dauroh',
  title: 'Dauroh Uji',
  status: 'published',
  timezone: 'Asia/Jakarta',
  banner_url: '/poster.jpg',
  capacity: 10,
  registered: 1,
  registration_opens_at: fromNow(-1),
  registration_closes_at: fromNow(1),
}

function renderPage(event: object = {}, hash = '') {
  globals.testEvent = { ...OPEN, ...event }
  globals.testHash = hash
  const html = renderToStaticMarkup(createElement(PublicEventPage, { slug: 'dauroh' }))
  const [intro, panel] = html.split(/(?=<section[^>]*aria-label="Tiket acara")/)
  const jump = intro.match(/<button[^>]*>([^<]*)<svg/)
  return { intro, panel, jump: jump?.[0] ?? '', label: jump?.[1] ?? '' }
}

test('an open event offers its own button text between the title and the poster', () => {
  assert.equal(renderPage().label, 'Daftar dan dapatkan tiket')
  const { intro, label } = renderPage({ cta_text: 'Ikut kajian' })
  assert.equal(label, 'Ikut kajian')
  assert.ok(intro.indexOf('</h1>') < intro.indexOf('Ikut kajian'))
  assert.ok(intro.indexOf('Ikut kajian') < intro.indexOf('POSTER'))
})

test('a full event offers the waiting list, and the panel holds that form', () => {
  const { label, panel } = renderPage({ registered: 10, cta_text: 'Ikut kajian' })
  assert.equal(label, 'Masuk daftar tunggu')
  assert.match(panel, /<form[^>]*data-signup-form/)
})

test('an event that cannot be joined has no button', () => {
  const closedStates = [
    { registration_opens_at: fromNow(0.5) },
    { registration_closes_at: fromNow(-0.5) },
    { registered: 10, is_private: true },
    { status: 'closed' },
    { status: 'cancelled' },
    { status: 'archived' },
  ]
  for (const event of closedStates) assert.equal(renderPage(event).jump, '', JSON.stringify(event))
})

test('the button shows below lg only, and only while the panel holds a sign-up form', () => {
  const { intro, jump } = renderPage()
  const classes = jump.match(/class="([^"]*)"/)?.[1].split(' ') ?? []
  assert.ok(classes.includes('hidden'))
  assert.ok(classes.includes('max-lg:group-has-data-signup-form/event:flex'))
  assert.ok(classes.includes('min-h-12'))
  assert.match(intro, /class="group\/event /)
  for (const hash of ['', '#invite=uji']) {
    assert.match(renderPage({}, hash).panel, /data-signup-form/, hash)
  }
  for (const hash of ['#ticket=uji', '#recover=uji', '#waitlist=uji']) {
    assert.doesNotMatch(renderPage({}, hash).panel, /data-signup-form/, hash)
  }
})

test('pressing the button focuses the panel and scrolls without forced motion', () => {
  const calls: unknown[] = []
  const panel = {
    current: {
      focus: (options: unknown) => calls.push(['focus', options]),
      scrollIntoView: (options: unknown) => calls.push(['scroll', options]),
    },
  }
  const button = SignupJump({ event: OPEN, panel })
  assert.equal(button.props.type, 'button')
  const { window: originalWindow } = globals
  try {
    for (const [reduced, behavior] of [
      [true, 'auto'],
      [false, 'smooth'],
    ]) {
      calls.length = 0
      // No location or history here: touching the hash would throw.
      globals.window = { matchMedia: () => ({ matches: reduced }) }
      button.props.onClick()
      assert.deepEqual(calls, [
        ['focus', { preventScroll: true }],
        ['scroll', { behavior, block: 'start' }],
      ])
    }
    assert.match(renderPage().panel, /^<section[^>]*tabindex="-1"/)
  } finally {
    globals.window = originalWindow
  }
})
