import { createFileRoute } from '@tanstack/react-router'

import { Settings } from '@/components/events/admin/settings-page'

export const Route = createFileRoute('/(app)/settings/')({ component: Settings })
