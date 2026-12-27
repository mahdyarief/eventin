import { createFileRoute } from '@tanstack/react-router'

import SpeakerTable from '@/components/block/master/speaker/table'

export const Route = createFileRoute('/(app)/master/speakers/')({
  component: RouteComponent,
})

function RouteComponent() {
  return (
    <div className="flex flex-col gap-6">
      <div className="flex flex-col gap-1">
        <h1 className="text-2xl font-semibold tracking-tight">Pemateri</h1>
        <p className="text-muted-foreground text-sm">
          Direktori ustaz dan pemateri yang dapat digunakan kembali pada formulir acara.
        </p>
      </div>

      <SpeakerTable />
    </div>
  )
}
