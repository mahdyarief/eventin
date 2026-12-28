import { createFileRoute } from '@tanstack/react-router'
import { PublicSeriesPage } from '@/components/events/public/PublicSeriesPage'

export const Route = createFileRoute('/s/$slug')({ component: SeriesRoute })

function SeriesRoute() {
  const { slug } = Route.useParams()
  return <PublicSeriesPage key={slug} slug={slug} />
}
