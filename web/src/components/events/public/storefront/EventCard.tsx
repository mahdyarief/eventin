import { IconClock, IconMapPin, IconMicrophone } from '@tabler/icons-react'
import { Link } from '@tanstack/react-router'

import { eventTime, registrationState } from '@/components/events/public/event-time'
import { Badge } from '@/components/ui/badge'
import { Card, CardContent } from '@/components/ui/card'
import type { PublicEvent } from '@/lib/api/queries/public-events'
import { formatHijriDate } from '@/lib/hijri-date'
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
    <Badge variant={statusVariant[item.bucket]} appearance="light" size="lg">
      {registrationState(item.event)}
    </Badge>
  )
}

export function EventDate({ event }: { event: PublicEvent }) {
  const hijriDate = formatHijriDate(event.starts_at, event.timezone)
  return (
    <time dateTime={event.starts_at}>
      {eventTime(event, {
        weekday: 'long',
        day: 'numeric',
        month: 'short',
        year: 'numeric',
        hour: '2-digit',
        minute: '2-digit',
        timeZoneName: 'short',
      })}
      {hijriDate && <span className="block text-muted-foreground">{hijriDate}</span>}
    </time>
  )
}

export function EventMeta({ event }: { event: PublicEvent }) {
  return (
    <ul className="grid gap-1.5 text-sm text-muted-foreground">
      <li className="flex gap-2">
        <IconClock size={16} className="mt-0.5 shrink-0" aria-hidden />
        <EventDate event={event} />
      </li>
      {event.speaker && (
        <li className="flex gap-2 wrap-anywhere">
          <IconMicrophone size={16} className="mt-0.5 shrink-0" aria-hidden />
          {event.speaker}
        </li>
      )}
      {event.location && (
        <li className="flex gap-2 wrap-anywhere">
          <IconMapPin size={16} className="mt-0.5 shrink-0" aria-hidden />
          {event.location}
        </li>
      )}
    </ul>
  )
}

export function SeatsLeft({ item }: { item: StorefrontItem }) {
  if (!item.isLowSeats || item.seatsLeft === null) return null
  return <p className="text-sm font-bold text-destructive">Sisa {item.seatsLeft} kursi</p>
}

function QuotaBar({ item }: { item: StorefrontItem }) {
  const { capacity, registered } = item.event
  if (capacity <= 0) return null
  const percent = Math.min(100, Math.round(item.fillRatio * 100))
  return (
    <div className="grid gap-1 text-xs text-muted-foreground">
      <div className="h-1.5 overflow-hidden rounded-full bg-muted" aria-hidden>
        <div className="h-full rounded-full bg-primary" style={{ width: `${percent}%` }} />
      </div>
      <span>
        {registered} dari {capacity} kursi terisi
      </span>
    </div>
  )
}

export function EventTitleLink({ event, className }: { event: PublicEvent; className?: string }) {
  return (
    <Link
      to="/e/$slug"
      params={{ slug: event.slug }}
      className={'wrap-anywhere hover:text-primary hover:underline ' + (className ?? '')}
    >
      {event.title}
    </Link>
  )
}

export function EventCard({ item }: { item: StorefrontItem }) {
  const { event } = item
  return (
    <Card className="h-full overflow-hidden">
      {event.banner_url && (
        <img
          src={event.banner_url}
          alt={event.title}
          loading="lazy"
          className="aspect-[16/9] w-full object-cover"
        />
      )}
      <CardContent className="flex grow flex-col gap-3">
        <StatusBadge item={item} />
        <h3 className="text-lg leading-tight font-extrabold tracking-tight">
          <EventTitleLink event={event} />
        </h3>
        <EventMeta event={event} />
        <div className="mt-auto grid gap-2 pt-1">
          <SeatsLeft item={item} />
          <QuotaBar item={item} />
        </div>
      </CardContent>
    </Card>
  )
}
