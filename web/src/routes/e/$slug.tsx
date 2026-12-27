import { createFileRoute } from '@tanstack/react-router'
import { PublicEventPage } from '@/components/events/public/public-event-page'

export const Route = createFileRoute('/e/$slug')({ component: EventRoute })

function EventRoute() {
  const { slug } = Route.useParams()
  return <PublicEventPage key={slug} slug={slug} />
}
