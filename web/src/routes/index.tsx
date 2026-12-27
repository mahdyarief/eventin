import { createFileRoute } from '@tanstack/react-router'

import { Agenda } from '@/components/events/public/agenda-page'

export const Route = createFileRoute('/')({ component: Agenda })
