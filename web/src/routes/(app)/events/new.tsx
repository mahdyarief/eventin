import { createFileRoute, redirect } from '@tanstack/react-router'

import { EventCreatePage } from '@/components/events/admin/EventCreatePage'
import { requireSession } from '@/lib/auth/handler'
import { ROLES } from '@/lib/constants/auth'

/** Only super users create events; the API enforces the same rule. */
export const Route = createFileRoute('/(app)/events/new')({
  beforeLoad: async () => {
    const session = await requireSession(true)
    if (session.user.role !== ROLES.SUPER_USER) throw redirect({ to: '/dashboard', replace: true })
  },
  component: EventCreatePage,
})
