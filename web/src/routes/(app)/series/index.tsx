import { createFileRoute } from '@tanstack/react-router'

import { SeriesPage } from '@/components/events/admin/series/SeriesPage'

export const Route = createFileRoute('/(app)/series/')({ component: SeriesPage })
