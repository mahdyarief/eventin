import { IconArrowRight, IconCheck, IconLink } from '@tabler/icons-react'
import { Link } from '@tanstack/react-router'
import { useState } from 'react'

import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import type { StorefrontSeriesGroup } from '@/lib/storefront'

import { EventDate, StatusBadge } from './EventCard'

export function SeriesShelf({ groups }: { groups: StorefrontSeriesGroup[] }) {
  if (groups.length === 0) return null
  return (
    <section aria-labelledby="series-heading" className="mt-12">
      <h2 id="series-heading" className="mb-5 text-2xl font-extrabold tracking-tight sm:text-3xl">
        Kajian berseri
      </h2>
      <ul className="grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
        {groups.map((group) => (
          <li key={group.slug}>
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
    <Card className="relative h-full transition-shadow hover:shadow-md">
      <CardContent className="flex grow flex-col gap-3 p-5 sm:p-6">
        <p className="text-sm font-semibold text-brass">{group.items.length} pertemuan</p>
        <h3 className="text-lg leading-snug font-extrabold tracking-tight sm:min-h-[2lh] sm:text-xl">
          <Link
            to="/s/$slug"
            params={{ slug: group.slug }}
            className="group/title wrap-anywhere underline-offset-4 outline-none after:absolute after:inset-0 after:rounded-xl hover:text-primary hover:underline focus-visible:text-primary focus-visible:after:ring-[3px] focus-visible:after:ring-ring/60 focus-visible:after:ring-inset"
          >
            {group.title}
            <IconArrowRight
              aria-hidden
              size={18}
              className="ms-1.5 inline-block align-[-0.15em] transition-transform group-hover/title:translate-x-0.5"
            />
          </Link>
        </h3>
        <div className="grid gap-1.5 text-sm text-muted-foreground">
          <p className="wrap-anywhere">
            Pertemuan berikutnya: <span className="text-foreground">{next.event.title}</span>
          </p>
          <EventDate event={next.event} strong />
          <StatusBadge item={next} />
        </div>
        <div className="mt-auto pt-2">
          <CopySeriesLink slug={group.slug} />
        </div>
      </CardContent>
    </Card>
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
      className="relative z-10 min-h-11"
      onClick={() => void copy()}
    >
      {label === 'Tautan disalin' ? <IconCheck aria-hidden /> : <IconLink aria-hidden />}
      <span aria-live="polite">{label}</span>
    </Button>
  )
}
