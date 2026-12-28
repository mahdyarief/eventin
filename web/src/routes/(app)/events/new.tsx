import { createFileRoute, redirect } from '@tanstack/react-router'

import { EventCreatePage } from '@/components/events/admin/EventCreatePage'
import { requireSession } from '@/lib/auth/handler'
import { PERMISSIONS } from '@/lib/constants/permissions'
import { hasPermission } from '@/lib/permissions'

/** Only users with events.create open this page; the API enforces the same rule. */
export const Route = createFileRoute('/(app)/events/new')({
  beforeLoad: async () => {
    const session = await requireSession(true)
    if (!hasPermission(session.user, PERMISSIONS.EVENTS_CREATE))
      throw redirect({ to: '/dashboard', replace: true })
  },
  component: EventCreatePage,
})
