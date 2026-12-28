import { IconCalendarEvent } from '@tabler/icons-react'
import { useQuery } from '@tanstack/react-query'
import { useState } from 'react'

import { LoadState, PublicShell } from '@/components/events/public/public-shell'
import { Button } from '@/components/ui/button'
import { Empty, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@/components/ui/empty'
import { Skeleton } from '@/components/ui/skeleton'
import { useOrganizer } from '@/lib/api/queries/organizer'
import { publicEventQueries } from '@/lib/api/queries/public-events'
import { buildStorefront, filterStorefront, type StorefrontChip } from '@/lib/storefront'

import { EventGrid } from './storefront/EventGrid'
import { FeaturedEvents } from './storefront/FeaturedEvents'
import { PastEvents } from './storefront/PastEvents'
import { SeriesShelf } from './storefront/SeriesShelf'
import { StorefrontFooter } from './storefront/StorefrontFooter'
import { StorefrontHero } from './storefront/StorefrontHero'
import { StorefrontToolbar } from './storefront/StorefrontToolbar'

export function Agenda() {
  const profile = useOrganizer()
  // publicEventQueries.list carries the 60s refreshSchedule polling.
  const events = useQuery(publicEventQueries.list)
  const [query, setQuery] = useState('')
  const [chip, setChip] = useState<StorefrontChip>('all')
  const now = Date.now()
  const storefront = buildStorefront(events.data ?? [], now)
  const results = filterStorefront(storefront.upcoming, { query: query.trim(), chip, now })
  const browsing = chip === 'all' && !query.trim()

  function resetFilters() {
    setQuery('')
    setChip('all')
  }

  function renderAgenda() {
    if (events.isPending) return <AgendaSkeleton />
    if (!events.data) return <LoadState pending={false} retry={() => void events.refetch()} />
    if (results.length) return <EventGrid items={results} />
    return <AgendaEmpty filtered={!browsing} onReset={resetFilters} />
  }

  return (
    <PublicShell>
      <title>{'Agenda acara · ' + (profile.name || profile.app_name)}</title>
      <StorefrontHero
        name={profile.name}
        description={profile.description}
        contact={profile.contact}
        nextOpen={storefront.nextOpen}
      />
      {browsing && <FeaturedEvents items={storefront.featured} />}
      <section aria-labelledby="agenda-heading" className="mt-12">
        <h2 id="agenda-heading" className="mb-5 text-2xl font-extrabold tracking-tight sm:text-3xl">
          Agenda acara
        </h2>
        {Boolean(events.data?.length) && (
          <StorefrontToolbar
            query={query}
            onQueryChange={setQuery}
            chip={chip}
            onChipChange={setChip}
            resultCount={results.length}
          />
        )}
        {renderAgenda()}
      </section>
      {browsing && <SeriesShelf groups={storefront.seriesGroups} />}
      <PastEvents items={storefront.past} />
      <StorefrontFooter contact={profile.contact} />
    </PublicShell>
  )
}

function AgendaSkeleton() {
  return (
    <div
      role="status"
      aria-label="Memuat acara"
      className="grid gap-5 sm:grid-cols-2 lg:grid-cols-3"
    >
      {[0, 1, 2].map((key) => (
        <Skeleton key={key} className="h-72 rounded-xl" />
      ))}
    </div>
  )
}

function AgendaEmpty({ filtered, onReset }: { filtered: boolean; onReset: () => void }) {
  return (
    <Empty className="border">
      <EmptyHeader>
        <EmptyMedia variant="icon">
          <IconCalendarEvent aria-hidden />
        </EmptyMedia>
        <EmptyTitle>{filtered ? 'Acara tidak ditemukan' : 'Belum ada acara terbuka'}</EmptyTitle>
        <EmptyDescription>
          {filtered
            ? 'Coba kata kunci atau filter lain.'
            : 'Jadwal berikutnya akan tampil di sini.'}
        </EmptyDescription>
      </EmptyHeader>
      {filtered && (
        <Button variant="outline" onClick={onReset}>
          Hapus pencarian dan filter
        </Button>
      )}
    </Empty>
  )
}
