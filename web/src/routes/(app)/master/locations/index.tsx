import { createFileRoute } from '@tanstack/react-router'

import LocationTable from '@/components/block/master/location/table'

export const Route = createFileRoute('/(app)/master/locations/')({
  component: RouteComponent,
})

function RouteComponent() {
  return (
    <div className="flex flex-col gap-6">
      <div className="flex flex-col gap-1">
        <h1 className="text-2xl font-semibold tracking-tight">Lokasi</h1>
        <p className="text-muted-foreground text-sm">
          Direktori lokasi acara beserta gerbang bawaan dan tautan Google Maps.
        </p>
      </div>

      <LocationTable />
    </div>
  )
}
