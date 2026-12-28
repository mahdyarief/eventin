import { createFileRoute } from '@tanstack/react-router'

import {
  isSeriesDetailTab,
  type SeriesDetailTab,
} from '@/components/events/admin/series/series-display'
import { SeriesDetailPage } from '@/components/events/admin/series/SeriesDetailPage'

type SeriesDetailSearch = {
  tab?: SeriesDetailTab
}

export const Route = createFileRoute('/(app)/series/$seriesId')({
  validateSearch: (search: Record<string, unknown>): SeriesDetailSearch => ({
    tab: isSeriesDetailTab(search.tab) ? search.tab : 'meetings',
  }),
  component: SeriesDetailRoute,
})

function SeriesDetailRoute() {
  const { seriesId } = Route.useParams()
  const { tab } = Route.useSearch()
  const navigate = Route.useNavigate()

  return (
    <SeriesDetailPage
      key={seriesId}
      seriesId={seriesId}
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
