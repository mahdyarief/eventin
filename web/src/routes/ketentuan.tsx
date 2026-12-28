import { createFileRoute } from '@tanstack/react-router'

import { TermsPage } from '@/components/legal/TermsPage'

export const Route = createFileRoute('/ketentuan')({ component: TermsPage })
