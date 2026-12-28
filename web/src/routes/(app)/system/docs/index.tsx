import { createFileRoute } from '@tanstack/react-router'

import { FeatureDocsPage } from '@/components/docs/feature-docs-page'

export const Route = createFileRoute('/(app)/system/docs/')({ component: FeatureDocsPage })
