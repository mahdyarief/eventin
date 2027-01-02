import { ArrowDown, ArrowRight } from 'lucide-react'
import { Link } from '@tanstack/react-router'

import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { formatEventTime } from '@/lib/event-date'
import type { StorefrontItem } from '@/lib/storefront'

import { Price, StatusBadge } from './EventCard'
import { EventDateTile } from './EventDateTile'

/** The nearest bookable event, joined to the bottom of the hero. */
export function NextEventPanel({ item }: { item: StorefrontItem }) {
  const { event } = item
  return (
    <div className="grid bg-card sm:grid-cols-[auto_1fr]">
      <EventDateTile event={event} bucket={item.bucket} className="sm:min-w-52 sm:px-12 sm:py-8">
        <StatusBadge item={item} plain />
      </EventDateTile>
      <div className="grid min-w-0 gap-5 px-5 py-6 sm:p-8 lg:grid-cols-[1fr_auto_auto] lg:items-center lg:gap-10">
        <div className="min-w-0">
          <h2 className="text-2xl leading-tight font-extrabold tracking-tight text-balance wrap-anywhere">
            {event.title}
          </h2>
          <p className="mt-2 text-sm leading-relaxed text-muted-foreground wrap-anywhere">
            <span className="font-semibold text-foreground tabular-nums">
              {formatEventTime(event)}
            </span>
            {event.location && ` · ${event.location}`}
          </p>
        </div>
        <Price event={event} />
        <Button
          asChild
          size="lg"
          className="min-h-12 px-6 text-base font-bold sm:justify-self-start"
        >
          <Link to="/e/$slug" params={{ slug: event.slug }}>
            Daftar acara ini
            <span className="sr-only">: {event.title}</span>
            <ArrowRight aria-hidden />
          </Link>
        </Button>
      </div>
    </div>
  )
}

/** Same place as the event panel when nothing can be booked. */
export function NextEventNote({ note, showAgenda }: { note: string; showAgenda: boolean }) {
  return (
    <div className="flex flex-wrap items-center justify-between gap-4 bg-accent px-5 py-6 sm:px-12 sm:py-8">
      <p className="text-lg font-bold text-pretty text-accent-foreground">{note}</p>
      {showAgenda && (
        <Button asChild size="lg" className="min-h-12 px-6 text-base font-bold">
          <a href="#agenda-heading">
            Lihat agenda <ArrowDown aria-hidden />
          </a>
        </Button>
      )}
    </div>
  )
}

/** Holds the panel's space so the agenda does not jump when events arrive. */
export function NextEventSkeleton() {
  return (
    <div aria-hidden className="grid bg-card sm:grid-cols-[13rem_1fr]">
      <div className="h-22 bg-muted sm:h-53" />
      <div className="grid content-center gap-3 px-5 py-6 sm:p-8">
        <Skeleton className="h-7 w-3/4 max-w-md" />
        <Skeleton className="h-5 w-1/2 max-w-xs" />
        <Skeleton className="mt-22 h-12 w-full lg:hidden" />
      </div>
    </div>
  )
}
