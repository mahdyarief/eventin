import { ArrowUpRight, CalendarDays, Clock, MapPin, Mic, Ticket } from 'lucide-react'
import { useQuery } from '@tanstack/react-query'

import { LoadState } from '@/components/events/public/public-shell'
import { EventDate, MetaItem, StatusBadge } from '@/components/events/public/storefront/EventCard'
import { Empty, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@/components/ui/empty'
import { Skeleton } from '@/components/ui/skeleton'
import { useOrganizer } from '@/lib/api/queries/organizer'
import { publicEventQueries, type PublicEvent } from '@/lib/api/queries/public-events'
import { formatPrice } from '@/lib/price'
import { buildStorefront, type StorefrontItem } from '@/lib/storefront'

import { useHomeTitle } from './use-home-title'

const MAX_ITEMS = 6

const isBookable = (item: StorefrontItem) => item.bucket === 'open' || item.bucket === 'soon'

/** Compact agenda for other sites to iframe: no app chrome, links open the full page in a new tab. */
export function EmbedAgenda() {
  const profile = useOrganizer()
  const homeTitle = useHomeTitle()
  const events = useQuery(publicEventQueries.list)
  const items = buildStorefront(events.data ?? [], Date.now())
    .upcoming.filter(isBookable)
    .slice(0, MAX_ITEMS)

  function renderList() {
    if (events.isPending) return <EmbedSkeleton />
    if (!events.data) return <LoadState pending={false} retry={() => void events.refetch()} />
    if (!items.length) return <EmbedEmpty />
    return (
      <ul className="grid gap-3">
        {items.map((item) => (
          <li key={item.event.id}>
            <EmbedItem item={item} />
          </li>
        ))}
      </ul>
    )
  }

  return (
    <div
      lang="id"
      className="min-h-svh bg-background p-4 font-sans text-foreground light-scope [color-scheme:light]"
    >
      <title>{homeTitle}</title>
      <h1 className="mb-3 text-lg font-extrabold tracking-tight">
        Agenda {profile.name || profile.app_name}
      </h1>
      {renderList()}
      <a
        href="/"
        target="_blank"
        rel="noopener noreferrer"
        className="mt-4 inline-flex items-center gap-1 text-sm font-bold text-primary hover:underline focus-visible:underline"
      >
        Lihat semua acara <ArrowUpRight aria-hidden size={16} />
      </a>
    </div>
  )
}

function EmbedItem({ item }: { item: StorefrontItem }) {
  return (
    <a
      href={`/e/${encodeURIComponent(item.event.slug)}`}
      target="_blank"
      rel="noopener noreferrer"
      className="grid gap-2 rounded-xl border border-brass/30 bg-card p-4 hover:bg-accent focus-visible:ring-[3px] focus-visible:ring-ring/50 focus-visible:outline-none"
    >
      <StatusBadge item={item} />
      <span className="font-bold wrap-anywhere">{item.event.title}</span>
      <EventMeta event={item.event} />
    </a>
  )
}

function EventMeta({ event }: { event: PublicEvent }) {
  return (
    <ul className="grid gap-1.5 text-sm text-muted-foreground">
      <MetaItem Icon={Clock}>
        <EventDate event={event} strong />
      </MetaItem>
      {event.speaker && <MetaItem Icon={Mic}>{event.speaker}</MetaItem>}
      {event.location && <MetaItem Icon={MapPin}>{event.location}</MetaItem>}
      <MetaItem Icon={Ticket}>HTM: {formatPrice(event.price)}</MetaItem>
    </ul>
  )
}

function EmbedSkeleton() {
  return (
    <div role="status" aria-label="Memuat acara" className="grid gap-3">
      {[0, 1, 2].map((key) => (
        <Skeleton key={key} className="h-28 rounded-xl" />
      ))}
    </div>
  )
}

function EmbedEmpty() {
  return (
    <Empty className="border bg-card">
      <EmptyHeader>
        <EmptyMedia variant="icon">
          <CalendarDays aria-hidden />
        </EmptyMedia>
        <EmptyTitle>Belum ada pendaftaran terbuka</EmptyTitle>
        <EmptyDescription>Acara yang segera dibuka akan tampil di sini.</EmptyDescription>
      </EmptyHeader>
    </Empty>
  )
}
