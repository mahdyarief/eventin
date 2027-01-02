import { CalendarDays, Info } from 'lucide-react'
import { useQuery } from '@tanstack/react-query'
import { useEffect, useRef, useState } from 'react'

import { LoadState, PublicShell } from '@/components/events/public/public-shell'
import { Button } from '@/components/ui/button'
import { Empty, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@/components/ui/empty'
import { Skeleton } from '@/components/ui/skeleton'
import { useOrganizer } from '@/lib/api/queries/organizer'
import { publicEventQueries } from '@/lib/api/queries/public-events'
import { getKnownHomeSeoTitle, loadHomeSeoTitle, resolveHomeTitle } from '@/lib/home-title'
import { buildStorefront, filterStorefront, type StorefrontChip } from '@/lib/storefront'

import { EventGrid } from './storefront/EventGrid'
import { NextEventNote, NextEventPanel, NextEventSkeleton } from './storefront/NextEventPanel'
import { PastEvents } from './storefront/PastEvents'
import { SeriesShelf } from './storefront/SeriesShelf'
import { StorefrontFooter } from './storefront/StorefrontFooter'
import { StorefrontHero } from './storefront/StorefrontHero'
import { StorefrontToolbar } from './storefront/StorefrontToolbar'
import { usePreviewState } from './storefront/use-preview-state'

export function Agenda() {
  const profile = useOrganizer()
  // publicEventQueries.list carries the 60s refreshSchedule polling.
  const events = useQuery(publicEventQueries.list)
  const [query, setQuery] = useState('')
  const [chip, setChip] = useState<StorefrontChip>('all')
  const [seoTitle, setSeoTitle] = useState<string | null>(() => getKnownHomeSeoTitle())

  useEffect(() => {
    let active = true
    void loadHomeSeoTitle().then((title) => {
      if (active && title !== null) setSeoTitle(title)
    })
    return () => {
      active = false
    }
  }, [])
  const now = Date.now()
  const storefront = buildStorefront(events.data ?? [], now)
  const results = filterStorefront(storefront.upcoming, { query: query.trim(), chip, now })
  const browsing = chip === 'all' && !query.trim()
  const searchRef = useRef<HTMLInputElement>(null)
  const scheduled = storefront.upcoming.length > 0
  // Every upcoming event is full or closed: nothing can be booked right now.
  const allFull =
    scheduled &&
    storefront.upcoming.every((item) => item.bucket !== 'open' && item.bucket !== 'soon')

  function resetFilters() {
    setQuery('')
    setChip('all')
    // The reset button lives in the empty state, which unmounts; return focus to the search.
    searchRef.current?.focus()
  }

  function renderHeroPanel() {
    if (events.isPending) return <NextEventSkeleton />
    if (storefront.nextOpen) return <NextEventPanel item={storefront.nextOpen} />
    if (!events.data) return null
    return <NextEventNote note={heroNote()} showAgenda={scheduled} />
  }

  function heroNote() {
    if (!scheduled) return 'Jadwal pendaftaran berikutnya segera tampil.'
    if (allFull) return 'Semua acara mendatang sedang penuh atau ditutup.'
    return 'Pendaftaran acara berikutnya segera dibuka.'
  }

  function renderAgenda() {
    if (events.isPending) return <AgendaSkeleton />
    if (!events.data) return <LoadState pending={false} retry={() => void events.refetch()} />
    if (!scheduled) return <AgendaEmpty kind="unscheduled" />
    if (!results.length) return <AgendaEmpty kind="no_results" onReset={resetFilters} />
    return (
      <>
        {allFull && browsing && <AllFullNotice />}
        <EventGrid items={results} />
      </>
    )
  }

  const preview = usePreviewState()
  // Only "/" renders the storefront SEO title; other routes own their own <title>.
  const effectiveSeoTitle = preview.status === 'active' ? (preview.seo.title ?? '') : seoTitle
  const homeTitle = resolveHomeTitle(effectiveSeoTitle, profile.name || profile.app_name)

  return (
    <PublicShell>
      <title>{homeTitle}</title>
      <StorefrontHero
        name={profile.name}
        description={profile.description}
        contact={profile.contact}
      >
        {renderHeroPanel()}
      </StorefrontHero>
      <section aria-labelledby="agenda-heading" className="mt-16 sm:mt-24">
        <h2 id="agenda-heading" className="mb-6 scroll-mt-6 text-section">
          Agenda acara
        </h2>
        {scheduled && (
          <StorefrontToolbar
            inputRef={searchRef}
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
      <StorefrontFooter name={profile.name} contact={profile.contact} />
    </PublicShell>
  )
}

function AgendaSkeleton() {
  return (
    <div role="status" aria-label="Memuat acara">
      <Skeleton className="mb-8 h-48 rounded-lg sm:h-36 lg:h-12" />
      <div className="grid gap-5 lg:grid-cols-2 lg:gap-6">
        {[0, 1, 2, 3].map((key) => (
          <AgendaCardSkeleton key={key} />
        ))}
      </div>
    </div>
  )
}

function AgendaCardSkeleton() {
  return (
    <div className="flex flex-col overflow-hidden rounded-xl border bg-card sm:h-64 sm:flex-row">
      <div className="h-24 bg-muted sm:h-auto sm:w-42" />
      <div className="flex grow flex-col gap-3 p-5 sm:p-6">
        <Skeleton className="h-7 w-4/5" />
        <Skeleton className="h-4 w-2/5" />
        <Skeleton className="h-4 w-3/5" />
        <Skeleton className="mt-auto h-9 w-full" />
      </div>
    </div>
  )
}

function AllFullNotice() {
  return (
    <p className="mb-5 flex gap-2 rounded-xl border border-brass/30 bg-card p-4 text-sm text-foreground">
      <Info aria-hidden size={18} className="mt-0.5 shrink-0 text-brass" />
      Semua acara mendatang sedang penuh atau ditutup. Buka detail acara untuk melihat daftar tunggu
      atau jadwal pendaftaran.
    </p>
  )
}

const emptyCopy = {
  unscheduled: {
    title: 'Belum ada acara terjadwal',
    description: 'Jadwal kajian berikutnya akan tampil di sini.',
  },
  no_results: {
    title: 'Acara tidak ditemukan',
    description: 'Pencarian hanya mencakup acara mendatang. Coba kata kunci atau filter lain.',
  },
}

function AgendaEmpty({ kind, onReset }: { kind: keyof typeof emptyCopy; onReset?: () => void }) {
  return (
    <Empty className="border bg-card">
      <EmptyHeader>
        <EmptyMedia variant="icon">
          <CalendarDays aria-hidden />
        </EmptyMedia>
        <EmptyTitle>{emptyCopy[kind].title}</EmptyTitle>
        <EmptyDescription>{emptyCopy[kind].description}</EmptyDescription>
      </EmptyHeader>
      {onReset && (
        <Button variant="outline" onClick={onReset}>
          Hapus pencarian dan filter
        </Button>
      )}
    </Empty>
  )
}
