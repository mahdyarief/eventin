import { useQuery } from '@tanstack/react-query'

import SectionCard from '@/components/block/common/section-card'
import { Badge } from '@/components/ui/badge'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import { queries } from '@/lib/api/queries'

/** API liveness, polled by the health query. */
export default function HealthCard() {
  const { data, isLoading, isError, error } = useQuery(queries.health.get())

  function renderHealth() {
    if (isLoading) return <p className="text-sm text-muted-foreground">Checking...</p>
    if (isError) return <p className="text-sm text-destructive">{axiosErrorMessage(error)}</p>
    return (
      <div className="flex items-center justify-between gap-4 text-sm">
        <span className="text-muted-foreground">Database-backed API</span>
        <Badge variant={data?.status === 'ok' ? 'success' : 'destructive'} appearance="light">
          {data?.status ?? 'unknown'}
        </Badge>
      </div>
    )
  }
  return (
    <SectionCard title="API health" description="GET /health — refreshed every 30 seconds.">
      {renderHealth()}
    </SectionCard>
  )
}
