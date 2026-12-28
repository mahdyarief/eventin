import { createFileRoute } from '@tanstack/react-router'

import { EmbedAgenda } from '@/components/events/public/embed-agenda'

// Framable widget: the server allows any site to iframe this path only.
export const Route = createFileRoute('/embed/agenda')({ component: EmbedAgenda })
