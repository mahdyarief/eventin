import { Check, Link2 } from 'lucide-react'
import { Link } from '@tanstack/react-router'
import { useState } from 'react'

import { Button } from '@/components/ui/button'
import type { StorefrontSeriesGroup } from '@/lib/storefront'

import { EventDate, StatusBadge } from './EventCard'

export function SeriesShelf({ groups }: { groups: StorefrontSeriesGroup[] }) {
  if (groups.length === 0) return null
  return (
    <section aria-labelledby="series-heading" className="mt-16 sm:mt-24">
      <h2 id="series-heading" className="mb-6 text-section">
        Kajian berseri
      </h2>
      <ul className="grid gap-5 lg:grid-cols-2 lg:gap-6">
        {groups.map((group) => (
          <li key={group.slug} className="min-w-0 lg:last:odd:col-span-2">
            <SeriesCard group={group} />
          </li>
        ))}
      </ul>
    </section>
  )
}

function SeriesCard({ group }: { group: StorefrontSeriesGroup }) {
  const next = group.nextItem
  return (
    <div className="relative flex h-full flex-col gap-6 rounded-xl bg-muted p-5 transition-colors hover:bg-accent sm:flex-row sm:items-end sm:justify-between sm:p-6">
      <div className="min-w-0">
        <h3 className="text-xl leading-snug font-extrabold tracking-tight text-balance">
          <Link
            to="/s/$slug"
            params={{ slug: group.slug }}
            className="wrap-anywhere underline-offset-4 outline-none after:absolute after:inset-0 after:rounded-xl hover:text-primary hover:underline focus-visible:text-primary focus-visible:after:ring-[3px] focus-visible:after:ring-ring/60 focus-visible:after:ring-inset"
          >
            {group.title}
          </Link>
        </h3>
        <p className="mt-1 text-sm text-muted-foreground">{group.items.length} pertemuan</p>
        <div className="mt-5 grid gap-1.5 text-sm text-muted-foreground">
          <p className="wrap-anywhere">
            Pertemuan berikutnya: <span className="text-foreground">{next.event.title}</span>
          </p>
          <EventDate event={next.event} strong />
          <StatusBadge item={next} />
        </div>
      </div>
      <CopySeriesLink slug={group.slug} />
    </div>
  )
}

// Built from origin + slug, never location.href: fragments carry ticket and waitlist tokens.
function CopySeriesLink({ slug }: { slug: string }) {
  const [label, setLabel] = useState('Salin tautan')
  async function copy() {
    try {
      await navigator.clipboard.writeText(new URL('/s/' + slug, window.location.origin).href)
      setLabel('Tautan disalin')
    } catch {
      setLabel('Gagal menyalin')
    }
    window.setTimeout(() => setLabel('Salin tautan'), 2000)
  }
  return (
    <Button
      type="button"
      variant="outline"
      size="sm"
      radius="full"
      className="relative z-10 min-h-11 shrink-0 self-start sm:self-auto"
      onClick={() => void copy()}
    >
      {label === 'Tautan disalin' ? <Check aria-hidden /> : <Link2 aria-hidden />}
      <span aria-live="polite">{label}</span>
    </Button>
  )
}
