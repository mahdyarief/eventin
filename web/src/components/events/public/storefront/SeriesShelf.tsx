import { IconArrowRight } from '@tabler/icons-react'
import { Link } from '@tanstack/react-router'

import { Card, CardContent } from '@/components/ui/card'
import type { StorefrontSeriesGroup } from '@/lib/storefront'

import { EventDate } from './EventCard'

export function SeriesShelf({ groups }: { groups: StorefrontSeriesGroup[] }) {
  if (groups.length === 0) return null
  return (
    <section aria-labelledby="series-heading" className="mt-12">
      <h2 id="series-heading" className="mb-5 text-2xl font-extrabold tracking-tight">
        Kajian berseri
      </h2>
      <ul className="grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
        {groups.map((group) => (
          <li key={group.slug}>
            <Card className="h-full">
              <CardContent className="grid gap-2">
                <p className="text-sm text-muted-foreground">{group.items.length} pertemuan</p>
                <h3 className="text-lg leading-tight font-extrabold tracking-tight">
                  <Link
                    to="/s/$slug"
                    params={{ slug: group.slug }}
                    className="inline-flex items-center gap-1.5 wrap-anywhere hover:text-primary hover:underline"
                  >
                    {group.title}
                    <IconArrowRight size={18} className="shrink-0" aria-hidden />
                  </Link>
                </h3>
                <p className="text-sm text-muted-foreground">
                  Berikutnya: {group.nextItem.event.title}
                </p>
                <div className="text-sm text-muted-foreground">
                  <EventDate event={group.nextItem.event} />
                </div>
              </CardContent>
            </Card>
          </li>
        ))}
      </ul>
    </section>
  )
}
