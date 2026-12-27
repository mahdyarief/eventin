import { createFileRoute } from '@tanstack/react-router'

import { AttendeeDirectoryPage } from '@/components/events/admin/attendees/AttendeeDirectoryPage'

export const Route = createFileRoute('/(app)/attendees/')({ component: AttendeeDirectoryPage })
