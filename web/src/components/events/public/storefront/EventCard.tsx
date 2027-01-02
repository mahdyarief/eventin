import { Clock, MapPin, Mic, type LucideIcon } from 'lucide-react'
import { Link } from '@tanstack/react-router'
import type { ReactNode } from 'react'

import { registrationState } from '@/components/events/public/event-time'
import { Badge } from '@/components/ui/badge'
import { Card } from '@/components/ui/card'
import type { PublicEvent } from '@/lib/api/queries/public-events'
import { formatEventSchedule, formatEventTime } from '@/lib/event-date'
import { formatPrice } from '@/lib/price'
import type { StorefrontBucket, StorefrontItem } from '@/lib/storefront'

import { EventDateTile } from './EventDateTile'

// The text comes from registrationState (SSOT); the bucket only picks the colour.
const statusVariant = {
  open: 'success',
  soon: 'info',
  full: 'warning',
  closed_upcoming: 'secondary',
  past: 'secondary',
} as const satisfies Record<StorefrontBucket, string>

/** `plain` drops the fill for surfaces that already carry the status colour. */
export function StatusBadge({ item, plain = false }: { item: StorefrontItem; plain?: boolean }) {
  return (
    <Badge
      variant={statusVariant[item.bucket]}
      appearance={plain ? 'ghost' : 'light'}
      className={plain ? 'font-bold' : 'w-fit self-start'}
    >
      {registrationState(item.event)}
    </Badge>
  )
}

/** Both calendars and the time. `strong` inks the line. */
export function EventDate({ event, strong = false }: { event: PublicEvent; strong?: boolean }) {
  return (
    <time
      dateTime={event.starts_at}
      className={strong ? 'font-medium text-foreground tabular-nums' : undefined}
    >
      {formatEventSchedule(event)}
    </time>
  )
}

export function MetaItem({ Icon, children }: { Icon: LucideIcon; children: ReactNode }) {
  return (
    <li className="flex gap-2.5 wrap-anywhere">
      <Icon size={16} className="mt-0.5 shrink-0" aria-hidden />
      {/* dir="auto" keeps Arabic honorifics and names in their own direction. */}
      <span className="min-w-0" dir="auto">
        {children}
      </span>
    </li>
  )
}

// item.usedSeats (registered + offered) drives both the bar and the text, as in registrationState.
function QuotaBar({ item }: { item: StorefrontItem }) {
  const { capacity } = item.event
  const { registered, offered } = item
  if (capacity <= 0 || item.seatsLeft === null) return null
  const percent = Math.min(100, Math.round(item.fillRatio * 100))
  return (
    <div className="grid grow gap-2 text-xs text-muted-foreground">
      <p className="flex flex-wrap gap-x-3">
        <span className={'font-bold ' + (item.isLowSeats ? 'text-destructive' : 'text-foreground')}>
          {item.seatsLeft > 0
            ? `${item.seatsLeft} dari ${capacity} kursi tersedia`
            : `Kuota ${capacity} kursi penuh`}
        </span>
        <span>{registered} terdaftar</span>
        {offered > 0 && <span>{offered} sedang ditawarkan</span>}
      </p>
      <div
        role="progressbar"
        aria-label="Kursi terisi"
        aria-valuemin={0}
        aria-valuemax={capacity}
        aria-valuenow={Math.min(capacity, item.usedSeats)}
        className="h-1 overflow-hidden rounded-full bg-muted"
      >
        <div className="h-full rounded-full bg-primary" style={{ width: `${percent}%` }} />
      </div>
    </div>
  )
}

export function Price({ event }: { event: PublicEvent }) {
  return (
    <p className="grid gap-0.5 text-xs text-muted-foreground">
      HTM
      <span className="text-base leading-tight font-extrabold text-foreground tabular-nums">
        {formatPrice(event.price)}
      </span>
    </p>
  )
}

/** `stretched` covers the nearest `relative` card with the link and its focus ring. */
export function EventTitleLink({
  event,
  className,
  stretched = false,
}: {
  event: PublicEvent
  className?: string
  stretched?: boolean
}) {
  return (
    <Link
      to="/e/$slug"
      params={{ slug: event.slug }}
      className={
        'wrap-anywhere hover:text-primary hover:underline ' +
        (stretched
          ? 'underline-offset-4 outline-none after:absolute after:inset-0 after:rounded-xl focus-visible:text-primary focus-visible:after:ring-[3px] focus-visible:after:ring-ring/60 focus-visible:after:ring-inset '
          : '') +
        (className ?? '')
      }
    >
      {event.title}
    </Link>
  )
}

export function EventCard({ item }: { item: StorefrontItem }) {
  const { event } = item
  return (
    <Card className="relative h-full overflow-hidden transition-colors hover:border-primary sm:flex-row">
      <EventDateTile event={event} bucket={item.bucket} className="sm:w-42 sm:shrink-0">
        <div className="flex flex-col items-end gap-1.5 sm:mt-auto sm:items-start">
          <StatusBadge item={item} plain />
          {item.isStartedWhileOpen && (
            <Badge variant="info" appearance="light">
              Sedang berlangsung
            </Badge>
          )}
        </div>
      </EventDateTile>
      <div className="flex min-w-0 grow flex-col p-5 sm:p-6">
        <h3 className="text-xl leading-snug font-extrabold tracking-tight text-balance">
          <EventTitleLink event={event} stretched />
        </h3>
        <ul className="mt-3 mb-6 grid gap-1.5 text-sm text-muted-foreground">
          <MetaItem Icon={Clock}>
            <span className="font-semibold text-foreground tabular-nums">
              {formatEventTime(event)}
            </span>
          </MetaItem>
          {event.location && <MetaItem Icon={MapPin}>{event.location}</MetaItem>}
          {event.speaker && <MetaItem Icon={Mic}>{event.speaker}</MetaItem>}
        </ul>
        <div className="mt-auto flex items-end gap-6 border-t pt-4">
          <Price event={event} />
          <QuotaBar item={item} />
        </div>
      </div>
    </Card>
  )
}
