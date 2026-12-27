import { createFileRoute } from '@tanstack/react-router'

import { EventDetailPage } from '@/components/events/admin/EventDetailPage'
import { isEventDetailTab, type EventDetailTab } from '@/components/events/admin/event-display'

type EventDetailSearch = {
  tab?: EventDetailTab
}

export const Route = createFileRoute('/(app)/events/$eventId')({
  validateSearch: (search: Record<string, unknown>): EventDetailSearch => ({
    tab: isEventDetailTab(search.tab) ? search.tab : undefined,
  }),
  component: EventDetailRoute,
})

function EventDetailRoute() {
  const { eventId } = Route.useParams()
  const { tab } = Route.useSearch()
  const navigate = Route.useNavigate()

  return (
    <EventDetailPage
      key={eventId}
      eventId={eventId}
      tab={tab}
      onTabChange={(next) => {
        void navigate({
          search: { tab: next },
          replace: true,
        })
      }}
    />
  )
}
