import { createFileRoute } from '@tanstack/react-router'

import { EmailHistoryPage } from '@/components/events/admin/EmailHistoryPage'

export const Route = createFileRoute('/(app)/email-history/')({ component: EmailHistoryPage })
