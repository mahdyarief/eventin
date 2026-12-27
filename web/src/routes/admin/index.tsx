import { createFileRoute } from '@tanstack/react-router'
import LoginPage from '@/components/block/auth/login-page'
import { redirectIfAuthenticated } from '@/lib/auth/handler'

export const Route = createFileRoute('/admin/')({
  beforeLoad: () => redirectIfAuthenticated(true),
  component: () => <LoginPage admin />,
})
