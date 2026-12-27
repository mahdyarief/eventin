import { createFileRoute } from '@tanstack/react-router'

import { Dashboard } from '@/components/events/admin/dashboard-page'

export const Route = createFileRoute('/(app)/dashboard/')({ component: Dashboard })
