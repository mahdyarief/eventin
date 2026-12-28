import { Card } from '@/components/ui/card'
import type { StorefrontItem } from '@/lib/storefront'

import { EventMeta, EventTitleLink, SeatsLeft, StatusBadge } from './EventCard'

export function FeaturedEvents({ items }: { items: StorefrontItem[] }) {
  if (items.length === 0) return null
  return (
    <section aria-labelledby="featured-heading" className="mt-10">
      <h2 id="featured-heading" className="mb-5 text-2xl font-extrabold tracking-tight">
        Pilihan terdekat
      </h2>
      <ul className="grid gap-5 lg:grid-cols-2">
        {items.slice(0, 3).map((item, index) => (
          <li key={item.event.id} className="first:lg:col-span-2">
            <Card className={'h-full overflow-hidden ' + (index === 0 ? 'sm:flex-row' : '')}>
              <img
                src={item.event.banner_url || '/mosque.webp'}
                alt={item.event.title}
                loading="lazy"
                className={'aspect-[16/9] w-full object-cover ' + (index === 0 ? 'sm:w-1/2' : '')}
              />
              <div className="flex grow flex-col gap-3 p-5 sm:p-7">
                <StatusBadge item={item} />
                <h3 className="text-xl leading-tight font-extrabold tracking-tight sm:text-2xl">
                  <EventTitleLink event={item.event} />
                </h3>
                <EventMeta event={item.event} />
                <SeatsLeft item={item} />
              </div>
            </Card>
          </li>
        ))}
      </ul>
    </section>
  )
}
