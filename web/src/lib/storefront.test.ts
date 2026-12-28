import assert from 'node:assert/strict'
import test from 'node:test'

import type { PublicEvent } from './api/services/public-events.ts'
import { buildStorefront, filterStorefront } from './storefront.ts'

const now = Date.parse('2026-12-15T03:00:00Z')
const day = 24 * 60 * 60 * 1000
const iso = (offsetDays: number) => new Date(now + offsetDays * day).toISOString()

function event(slug: string, overrides: Partial<PublicEvent> = {}): PublicEvent {
  return {
    id: slug,
    slug,
    title: 'Kajian ' + slug,
    speaker: 'Ustadz Ahmad',
    location: 'Masjid Raya',
    gate: '',
    starts_at: iso(5),
    timezone: 'Asia/Jakarta',
    registration_opens_at: iso(-5),
    registration_closes_at: iso(4),
    capacity: 100,
    registered: 10,
    checked_in: 0,
    status: 'published',
    ...overrides,
  }
}

const slugs = (items: { event: PublicEvent }[]) => items.map((item) => item.event.slug)

test('orders upcoming by bucket then start time, closed-but-upcoming last', () => {
  const store = buildStorefront(
    [
      event('closed', { status: 'closed', starts_at: iso(1) }),
      event('full', { registered: 100, starts_at: iso(2) }),
      event('soon', { registration_opens_at: iso(1), starts_at: iso(3) }),
      event('open-late', { starts_at: iso(9), registration_closes_at: iso(8) }),
      event('open-early', { starts_at: iso(2) }),
    ],
    now,
  )
  assert.deepEqual(slugs(store.upcoming), ['open-early', 'open-late', 'soon', 'full', 'closed'])
  assert.equal(store.upcoming.at(-1)?.bucket, 'closed_upcoming')
  assert.deepEqual(store.featured, [])
  assert.equal(store.nextOpen?.event.slug, 'open-early')
})

test('moves started-and-closed, cancelled and archived events to past, newest first', () => {
  const store = buildStorefront(
    [
      event('old', { starts_at: iso(-10), status: 'closed' }),
      event('recent', { starts_at: iso(-1), registration_closes_at: iso(-1) }),
      event('cancelled', { status: 'cancelled', starts_at: iso(3) }),
      event('archived', { status: 'archived', starts_at: iso(-20) }),
    ],
    now,
  )
  assert.deepEqual(slugs(store.past), ['cancelled', 'recent', 'old', 'archived'])
  assert.equal(store.upcoming.length, 0)
  assert.equal(store.nextOpen, undefined)
})

test('computes seats left, fill ratio and low-seat signal', () => {
  const [low, plenty, unlimited] = buildStorefront(
    [
      event('low', { capacity: 50, registered: 38, waitlist_offered: 2, starts_at: iso(1) }),
      event('plenty', { capacity: 50, registered: 10, starts_at: iso(2) }),
      event('zero', { capacity: 0, registered: 0, starts_at: iso(3) }),
    ],
    now,
  ).upcoming
  assert.deepEqual(
    [low.registered, low.offered, low.usedSeats, low.seatsLeft, low.fillRatio, low.isLowSeats],
    [38, 2, 40, 10, 0.8, true],
  )
  assert.deepEqual([plenty.seatsLeft, plenty.isLowSeats], [40, false])
  assert.deepEqual(
    [unlimited.usedSeats, unlimited.seatsLeft, unlimited.fillRatio, unlimited.isLowSeats],
    [0, null, 0, false],
  )
})

test('keeps a started event on the agenda while registration is still open', () => {
  const at = (time: string) => `2027-01-04T${time}:00+07:00`
  const minuteAfterStart = Date.parse(at('10:01'))
  const window = { starts_at: at('10:00'), registration_closes_at: at('12:00') }
  const store = buildStorefront(
    [
      event('ongoing', window),
      event('ongoing-full', { ...window, registered: 100 }),
      event('ongoing-closed', { ...window, status: 'closed' }),
      event('ahead', { starts_at: at('19:00'), registration_closes_at: at('18:00') }),
    ],
    minuteAfterStart,
  )
  assert.deepEqual(slugs(store.upcoming), ['ongoing', 'ahead', 'ongoing-full'])
  assert.deepEqual(
    store.upcoming.map((item) => [item.bucket, item.isStartedWhileOpen]),
    [
      ['open', true],
      ['open', false],
      ['full', true],
    ],
  )
  assert.deepEqual(slugs(store.past), ['ongoing-closed'])
  assert.equal(store.past[0].isStartedWhileOpen, false)
})

test('groups series meetings by position with the nearest upcoming meeting', () => {
  const series = (position: number) => ({ slug: 'fiqih', title: 'Fiqih Ibadah', position })
  const store = buildStorefront(
    [
      event('m3', { series: series(3), starts_at: iso(10), registration_closes_at: iso(9) }),
      event('m1', { series: series(1), starts_at: iso(-7), registration_closes_at: iso(-8) }),
      event('m2', { series: series(2), starts_at: iso(3) }),
      event('solo', { series: null }),
    ],
    now,
  )
  assert.equal(store.seriesGroups.length, 1)
  const [group] = store.seriesGroups
  assert.deepEqual([group.slug, group.title], ['fiqih', 'Fiqih Ibadah'])
  assert.deepEqual(slugs(group.items), ['m1', 'm2', 'm3'])
  assert.equal(group.nextItem.event.slug, 'm2')
})

test('picks the nearest series meeting as next even when it is full', () => {
  const series = (position: number) => ({ slug: 'sirah', title: 'Sirah Nabawiyah', position })
  const store = buildStorefront(
    [
      event('m2', { series: series(2), starts_at: iso(2), registration_closes_at: iso(1) }),
      event('m1', { series: series(1), starts_at: iso(1), registered: 100 }),
    ],
    now,
  )
  assert.deepEqual(slugs(store.upcoming), ['m2', 'm1'])
  assert.equal(store.seriesGroups[0].nextItem.event.slug, 'm1')
  assert.equal(store.seriesGroups[0].nextItem.bucket, 'full')
})

test('filters by chip and query without reordering', () => {
  const { upcoming } = buildStorefront(
    [
      event('open', { starts_at: iso(1), speaker: 'Ustadz Budi' }),
      event('soon', { registration_opens_at: iso(1), starts_at: iso(30) }),
      event('series', {
        is_series: true,
        series: { slug: 'tafsir', title: 'Tafsir Juz Amma', position: 1 },
        starts_at: iso(2),
      }),
    ],
    now,
  )
  const filter = (chip: Parameters<typeof filterStorefront>[1]['chip'], query = '') =>
    slugs(filterStorefront(upcoming, { chip, query, now }))
  assert.deepEqual(filter('all'), ['open', 'series', 'soon'])
  assert.deepEqual(filter('open'), ['open', 'series'])
  assert.deepEqual(filter('soon'), ['soon'])
  assert.deepEqual(filter('series'), ['series'])
  assert.deepEqual(filter('this_month'), ['open', 'series'])
  assert.deepEqual(filter('all', '  BUDI '), ['open'])
  assert.deepEqual(filter('all', 'juz amma'), ['series'])
  assert.deepEqual(filter('open', 'tidak ada'), [])
})

test('this_month uses the event time zone', () => {
  // 2026-12-31T18:00Z is already January 1st in Asia/Jakarta (UTC+7).
  const lateDecember = Date.parse('2026-12-31T10:00:00Z')
  const { upcoming } = buildStorefront(
    [
      event('new-year', {
        starts_at: '2026-12-31T18:00:00Z',
        registration_opens_at: '2026-12-01T00:00:00Z',
        registration_closes_at: '2026-12-31T17:00:00Z',
      }),
    ],
    lateDecember,
  )
  assert.deepEqual(
    filterStorefront(upcoming, { chip: 'this_month', query: '', now: lateDecember }),
    [],
  )
})
