import { ChevronDown } from 'lucide-react'
import { useState } from 'react'

import { registrationState } from '@/components/events/public/event-time'
import { HijriDate } from '@/components/events/public/HijriDate'
import { Button } from '@/components/ui/button'
import type { PublicEvent } from '@/lib/api/queries/public-events'
import { eventHijriDate, formatGregorianDate } from '@/lib/event-date'
import type { StorefrontItem } from '@/lib/storefront'

import { EventTitleLink } from './EventCard'

const PREVIEW_COUNT = 3

/** Archive below the agenda: the latest events as quiet rows, the rest behind one button. */
export function PastEvents({ items }: { items: StorefrontItem[] }) {
  const [expanded, setExpanded] = useState(false)
  if (items.length === 0) return null
  const visible = expanded ? items : items.slice(0, PREVIEW_COUNT)
  return (
    <section aria-labelledby="past-heading" className="mt-16 sm:mt-24">
      <div className="mb-6 flex flex-wrap items-center justify-between gap-x-6 gap-y-3">
        <div className="flex flex-wrap items-baseline gap-x-4">
          <h2 id="past-heading" className="text-section">
            Sudah berlalu
          </h2>
          <p className="text-sm text-muted-foreground">{items.length} acara</p>
        </div>
        {items.length > PREVIEW_COUNT && (
          <Button
            type="button"
            variant="outline"
            size="lg"
            radius="full"
            className="min-h-11"
            aria-expanded={expanded}
            aria-controls="past-list"
            onClick={() => setExpanded(!expanded)}
          >
            {expanded ? 'Tampilkan lebih sedikit' : 'Tampilkan semua'}
            <ChevronDown
              aria-hidden
              className={'transition-transform ' + (expanded ? 'rotate-180' : '')}
            />
          </Button>
        )}
      </div>
      <ul id="past-list" className="divide-y divide-foreground/15 rounded-xl bg-muted">
        {visible.map(({ event }) => (
          <PastEventRow key={event.id} event={event} />
        ))}
      </ul>
    </section>
  )
}

function PastEventRow({ event }: { event: PublicEvent }) {
  return (
    <li className="relative grid grid-cols-[1fr_auto] gap-x-6 gap-y-3 px-5 py-4 text-sm text-muted-foreground sm:grid-cols-[14rem_1fr_auto] sm:px-6">
      <time dateTime={event.starts_at}>
        {formatGregorianDate(event.starts_at, event.timezone)}
        <HijriDate text={eventHijriDate(event)} compact />
      </time>
      <div className="order-last col-span-2 min-w-0 sm:order-none sm:col-span-1">
        <h3 className="text-base leading-snug font-bold text-balance text-foreground">
          <EventTitleLink event={event} stretched />
        </h3>
        {event.location && <p className="mt-1 wrap-anywhere">{event.location}</p>}
      </div>
      <p className="text-xs leading-5 font-bold">{pastStatus(event)}</p>
    </li>
  )
}

// "Ditutup" describes registration; once the event is over the visitor needs "Selesai".
function pastStatus(event: PublicEvent) {
  const state = registrationState(event)
  return state === 'Ditutup' ? 'Selesai' : state
}
