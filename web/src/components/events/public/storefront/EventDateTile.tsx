import type { ReactNode } from 'react'

import type { PublicEvent } from '@/lib/api/queries/public-events'
import { eventHijriDate, formatGregorianDate, gregorianDateParts } from '@/lib/event-date'
import type { StorefrontBucket } from '@/lib/storefront'
import { cn } from '@/lib/utils'

import { HijriDate } from '../HijriDate'

// Pastel surface per status; the status text inside stays the real signal.
const surface = {
  open: 'bg-success-soft',
  soon: 'bg-info-soft',
  full: 'bg-warning-soft',
  closed_upcoming: 'bg-muted',
  past: 'bg-muted',
} as const satisfies Record<StorefrontBucket, string>

/** Calendar leaf with both dates: a row on phones, a column from `sm`. `children` holds the status. */
export function EventDateTile({
  event,
  bucket,
  className,
  children,
}: {
  event: PublicEvent
  bucket: StorefrontBucket
  className?: string
  children: ReactNode
}) {
  const { weekday, day, monthYear } = gregorianDateParts(event)
  const hijri = eventHijriDate(event)
  return (
    <div
      className={cn(
        'flex items-start justify-between gap-4 px-5 py-4 text-foreground sm:flex-col sm:p-6',
        surface[bucket],
        className,
      )}
    >
      <time dateTime={event.starts_at} className="min-w-0">
        <span className="sr-only">
          {[formatGregorianDate(event.starts_at, event.timezone), hijri]
            .filter(Boolean)
            .join(' / ')}
        </span>
        <span
          aria-hidden
          className="grid grid-cols-[auto_1fr] items-center gap-x-3.5 text-sm leading-snug sm:block"
        >
          <span className="row-span-2 text-date tabular-nums sm:mb-2 sm:block">{day}</span>
          <span className="self-end font-bold sm:block">{weekday}</span>
          <span className="self-start sm:block">{monthYear}</span>
        </span>
        <span aria-hidden>
          <HijriDate text={hijri} />
        </span>
      </time>
      {children}
    </div>
  )
}
