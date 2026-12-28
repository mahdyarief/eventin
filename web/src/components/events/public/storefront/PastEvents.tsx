import { IconChevronDown } from '@tabler/icons-react'

import { Button } from '@/components/ui/button'
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@/components/ui/collapsible'
import type { StorefrontItem } from '@/lib/storefront'

import { EventDate, EventTitleLink, StatusBadge } from './EventCard'

export function PastEvents({ items }: { items: StorefrontItem[] }) {
  if (items.length === 0) return null
  return (
    <section aria-labelledby="past-heading" className="mt-12">
      <Collapsible>
        <h2 id="past-heading">
          <CollapsibleTrigger asChild>
            <Button variant="ghost" size="lg" className="group min-h-11 px-0 text-lg font-bold">
              Sudah berlalu ({items.length})
              <IconChevronDown
                aria-hidden
                className="transition-transform group-data-[state=open]:rotate-180"
              />
            </Button>
          </CollapsibleTrigger>
        </h2>
        <CollapsibleContent>
          <ul className="mt-3 divide-y border-y">
            {items.map((item) => (
              <li key={item.event.id} className="flex flex-wrap items-start gap-x-4 gap-y-1 py-3">
                <div className="min-w-0 grow">
                  <h3 className="font-bold">
                    <EventTitleLink event={item.event} />
                  </h3>
                  <div className="text-sm text-muted-foreground">
                    <EventDate event={item.event} />
                  </div>
                </div>
                <StatusBadge item={item} />
              </li>
            ))}
          </ul>
        </CollapsibleContent>
      </Collapsible>
    </section>
  )
}
