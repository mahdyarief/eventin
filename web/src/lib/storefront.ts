import { registrationState } from '../components/events/public/event-time.ts'
import type { PublicEvent } from './api/services/public-events.ts'

export type StorefrontBucket = 'open' | 'soon' | 'full' | 'closed_upcoming' | 'past'
export type StorefrontChip = 'all' | 'open' | 'soon' | 'series' | 'this_month'

export interface StorefrontItem {
  event: PublicEvent
  bucket: StorefrontBucket
  /** Approved registrations; offered and usedSeats share the server's quota count. */
  registered: number
  /** Unexpired waitlist offers that already hold a seat. */
  offered: number
  usedSeats: number
  seatsLeft: number | null
  fillRatio: number
  isLowSeats: boolean
  /** Started but registration is still open, so it stays on the agenda. */
  isStartedWhileOpen: boolean
}

export interface StorefrontSeriesGroup {
  slug: string
  title: string
  items: StorefrontItem[]
  nextItem: StorefrontItem
}

export interface Storefront {
  /** Always empty: every bookable event already appears once in upcoming. */
  featured: StorefrontItem[]
  upcoming: StorefrontItem[]
  past: StorefrontItem[]
  seriesGroups: StorefrontSeriesGroup[]
  nextOpen?: StorefrontItem
}

const LOW_SEATS_RATIO = 0.2

// registrationState stays the SSOT for status; this table only maps its labels to buckets.
const bucketByState: Record<ReturnType<typeof registrationState>, StorefrontBucket> = {
  Terbuka: 'open',
  'Segera dibuka': 'soon',
  'Kuota penuh': 'full',
  Ditutup: 'closed_upcoming',
  Dibatalkan: 'past',
  Diarsipkan: 'past',
}

const bucketRank: Record<StorefrontBucket, number> = {
  open: 0,
  soon: 1,
  full: 2,
  closed_upcoming: 3,
  past: 4,
}

const startsAt = (item: StorefrontItem) => Date.parse(item.event.starts_at)

const hasStarted = (event: PublicEvent, now: number) => Date.parse(event.starts_at) < now

// Registration may close after the start (server allows it), so a start alone does not archive.
function bucketOf(event: PublicEvent, now: number): StorefrontBucket {
  const bucket = bucketByState[registrationState(event, now)]
  if (hasStarted(event, now) && bucket === 'closed_upcoming') return 'past'
  return bucket
}

function quotaOf(event: PublicEvent, bucket: StorefrontBucket) {
  const registered = event.registered
  const offered = event.waitlist_offered ?? 0
  const usedSeats = registered + offered
  if (event.capacity <= 0)
    return { registered, offered, usedSeats, seatsLeft: null, fillRatio: 0, isLowSeats: false }
  const seatsLeft = Math.max(0, event.capacity - usedSeats)
  const isLowSeats = bucket === 'open' && seatsLeft <= event.capacity * LOW_SEATS_RATIO
  const fillRatio = Math.min(1, usedSeats / event.capacity)
  return { registered, offered, usedSeats, seatsLeft, fillRatio, isLowSeats }
}

function toItem(event: PublicEvent, now: number): StorefrontItem {
  const bucket = bucketOf(event, now)
  const isStartedWhileOpen = bucket !== 'past' && hasStarted(event, now)
  return { event, bucket, ...quotaOf(event, bucket), isStartedWhileOpen }
}

const byUpcomingOrder = (a: StorefrontItem, b: StorefrontItem) =>
  bucketRank[a.bucket] - bucketRank[b.bucket] || startsAt(a) - startsAt(b)

function groupSeries(items: StorefrontItem[], upcoming: StorefrontItem[]): StorefrontSeriesGroup[] {
  const groups = new Map<string, StorefrontSeriesGroup>()
  // "Next" is the nearest meeting by date whatever its status; the card shows that status.
  for (const item of [...upcoming].sort((a, b) => startsAt(a) - startsAt(b))) {
    const series = item.event.series
    if (series && !groups.has(series.slug))
      groups.set(series.slug, { slug: series.slug, title: series.title, items: [], nextItem: item })
  }
  for (const item of items) groups.get(item.event.series?.slug ?? '')?.items.push(item)
  for (const group of groups.values())
    group.items.sort((a, b) => (a.event.series?.position ?? 0) - (b.event.series?.position ?? 0))
  return [...groups.values()]
}

/** Splits public events into storefront sections: bookable first, then closed, past last. */
export function buildStorefront(events: PublicEvent[], now: number): Storefront {
  const items = events.map((event) => toItem(event, now))
  const upcoming = items.filter((item) => item.bucket !== 'past').sort(byUpcomingOrder)
  const past = items
    .filter((item) => item.bucket === 'past')
    .sort((a, b) => startsAt(b) - startsAt(a))
  return {
    featured: [],
    upcoming,
    past,
    seriesGroups: groupSeries(items, upcoming),
    nextOpen: upcoming.find((item) => item.bucket === 'open'),
  }
}

function yearMonth(time: number, timeZone: string) {
  return new Intl.DateTimeFormat('en-CA', { timeZone, year: 'numeric', month: '2-digit' }).format(
    time,
  )
}

function matchesChip(item: StorefrontItem, chip: StorefrontChip, now: number) {
  const { event } = item
  switch (chip) {
    case 'open':
    case 'soon':
      return item.bucket === chip
    case 'series':
      return Boolean(event.series) || Boolean(event.is_series)
    case 'this_month':
      return (
        yearMonth(Date.parse(event.starts_at), event.timezone) === yearMonth(now, event.timezone)
      )
    default:
      return true
  }
}

function matchesQuery(event: PublicEvent, query: string) {
  if (!query) return true
  return [event.title, event.speaker, event.location, event.series?.title].some((field) =>
    field?.toLowerCase().includes(query),
  )
}

/** Applies the toolbar search and chip to storefront items without reordering them. */
export function filterStorefront(
  items: StorefrontItem[],
  opts: { query: string; chip: StorefrontChip; now: number },
): StorefrontItem[] {
  const query = opts.query.trim().toLowerCase()
  return items.filter(
    (item) => matchesChip(item, opts.chip, opts.now) && matchesQuery(item.event, query),
  )
}
