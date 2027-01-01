import { ArrowRight, Clock, MapPin, Mic, Ticket } from 'lucide-react'
import { Link } from '@tanstack/react-router'

import { registrationState } from '@/components/events/public/event-time'
import { Badge } from '@/components/ui/badge'
import { Card, CardContent } from '@/components/ui/card'
import type { PublicEvent } from '@/lib/api/queries/public-events'
import { formatEventSchedule } from '@/lib/event-date'
import { formatPrice } from '@/lib/price'
import type { StorefrontBucket, StorefrontItem } from '@/lib/storefront'

// The text comes from registrationState (SSOT); the bucket only picks the colour.
const statusVariant = {
  open: 'success',
  soon: 'info',
  full: 'warning',
  closed_upcoming: 'secondary',
  past: 'secondary',
} as const satisfies Record<StorefrontBucket, string>

export function StatusBadge({ item }: { item: StorefrontItem }) {
  return (
    <Badge variant={statusVariant[item.bucket]} appearance="light" className="w-fit self-start">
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

export function EventMeta({ event }: { event: PublicEvent }) {
  return (
    <ul className="grid gap-1.5 text-sm text-muted-foreground">
      <li className="flex gap-2">
        <Clock size={16} className="mt-0.5 shrink-0" aria-hidden />
        <EventDate event={event} strong />
      </li>
      {event.speaker && (
        <li className="flex gap-2 wrap-anywhere">
          <Mic size={16} className="mt-0.5 shrink-0" aria-hidden />
          {event.speaker}
        </li>
      )}
      {event.location && (
        <li className="flex gap-2 wrap-anywhere">
          <MapPin size={16} className="mt-0.5 shrink-0" aria-hidden />
          {event.location}
        </li>
      )}
      <li className="flex gap-2">
        <Ticket size={16} className="mt-0.5 shrink-0" aria-hidden />
        HTM: {formatPrice(event.price)}
      </li>
    </ul>
  )
}

// item.usedSeats (registered + offered) drives both the bar and the text, as in registrationState.
function QuotaBar({ item }: { item: StorefrontItem }) {
  const { capacity } = item.event
  const { registered, offered } = item
  if (capacity <= 0 || item.seatsLeft === null) return null
  const percent = Math.min(100, Math.round(item.fillRatio * 100))
  return (
    <div className="grid gap-1.5 text-xs text-muted-foreground">
      <div
        role="progressbar"
        aria-label="Kursi terisi"
        aria-valuemin={0}
        aria-valuemax={capacity}
        aria-valuenow={Math.min(capacity, item.usedSeats)}
        className="h-1.5 overflow-hidden rounded-full bg-muted"
      >
        <div className="h-full rounded-full bg-primary" style={{ width: `${percent}%` }} />
      </div>
      <p>
        <span
          className={
            item.isLowSeats ? 'font-bold text-destructive' : 'font-semibold text-foreground'
          }
        >
          {item.seatsLeft > 0
            ? `${item.seatsLeft} dari ${capacity} kursi tersedia`
            : `Kuota ${capacity} kursi penuh`}
        </span>
        {` · ${registered} terdaftar`}
        {offered > 0 && ` · ${offered} sedang ditawarkan`}
      </p>
    </div>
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
          ? 'group/title underline-offset-4 outline-none after:absolute after:inset-0 after:rounded-xl focus-visible:text-primary focus-visible:after:ring-[3px] focus-visible:after:ring-ring/60 focus-visible:after:ring-inset '
          : '') +
        (className ?? '')
      }
    >
      {event.title}
      {stretched && (
        <ArrowRight
          aria-hidden
          size={18}
          className="ms-1.5 inline-block align-[-0.15em] transition-transform group-hover/title:translate-x-0.5"
        />
      )}
    </Link>
  )
}

export function EventCard({ item }: { item: StorefrontItem }) {
  const { event } = item
  return (
    <Card className="relative h-full transition-shadow hover:shadow-md">
      <CardContent className="flex grow flex-col gap-3 p-5 sm:p-6">
        <div className="flex flex-wrap items-center gap-2">
          <StatusBadge item={item} />
          {item.isStartedWhileOpen && (
            <Badge variant="info" appearance="outline" className="w-fit">
              Sedang berlangsung
            </Badge>
          )}
        </div>
        <h3 className="text-lg leading-snug font-extrabold tracking-tight sm:min-h-[2lh] sm:text-xl">
          <EventTitleLink event={event} stretched />
        </h3>
        <EventMeta event={event} />
        <div className="mt-auto pt-2">
          <QuotaBar item={item} />
        </div>
      </CardContent>
    </Card>
  )
}
