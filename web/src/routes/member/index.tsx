import { createFileRoute } from '@tanstack/react-router'
import { MemberPage } from '@/components/events/public/member-page'
import { requireSession } from '@/lib/auth/handler'

export const Route = createFileRoute('/member/')({
  beforeLoad: async () => {
    await requireSession()
  },
  component: MemberPage,
})
