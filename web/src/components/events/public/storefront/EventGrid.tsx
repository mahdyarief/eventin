import type { StorefrontItem } from '@/lib/storefront'

import { EventCard } from './EventCard'

export function EventGrid({ items }: { items: StorefrontItem[] }) {
  return (
    <ul className="grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
      {items.map((item) => (
        <li key={item.event.id}>
          <EventCard item={item} />
        </li>
      ))}
    </ul>
  )
}
