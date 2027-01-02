import type { StorefrontItem } from '@/lib/storefront'

import { EventCard } from './EventCard'

export function EventGrid({ items }: { items: StorefrontItem[] }) {
  return (
    <ul className="grid gap-5 lg:grid-cols-2 lg:gap-6">
      {items.map((item) => (
        <li key={item.event.id} className="min-w-0 lg:last:odd:col-span-2">
          <EventCard item={item} />
        </li>
      ))}
    </ul>
  )
}
