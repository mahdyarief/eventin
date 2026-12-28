import { createFileRoute } from '@tanstack/react-router'
import { MemberPage } from '@/components/events/public/member-page'
import { requireSession } from '@/lib/auth/handler'

export const Route = createFileRoute('/member/')({
  validateSearch: (search: Record<string, unknown>): { series?: string; person?: string } => ({
    series: typeof search.series === 'string' ? search.series : undefined,
    person: typeof search.person === 'string' ? search.person : undefined,
  }),
  beforeLoad: async () => {
    await requireSession()
  },
  component: MemberPage,
})
