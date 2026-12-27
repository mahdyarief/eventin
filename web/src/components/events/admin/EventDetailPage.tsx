import { useQuery } from '@tanstack/react-query'
import { Link } from '@tanstack/react-router'
import { ArrowLeft, BarChart3, FileText, ScanLine, Users, UsersRound } from 'lucide-react'

import { EventDetailHeader } from '@/components/events/admin/EventDetailHeader'
import {
  EventAttendeesTab,
  EventCheckInTab,
  EventContentTab,
  EventSummaryTab,
  EventTeamTab,
} from '@/components/events/admin/EventDetailTabs'
import type { EventDetailTab } from '@/components/events/admin/event-display'
import { Button } from '@/components/ui/button'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import { queries } from '@/lib/api/queries'
import { adminEventQueries } from '@/lib/api/queries/admin-events'

function getAllowedTabs(isManager: boolean, consumptionEnabled?: boolean): EventDetailTab[] {
  if (isManager) return ['summary', 'attendees', 'checkin', 'content', 'team']
  if (consumptionEnabled) return ['checkin', 'content']
  return ['checkin']
}

export function EventDetailPage({
  eventId,
  tab,
  onTabChange,
}: {
  eventId: string
  tab?: EventDetailTab
  onTabChange: (next: EventDetailTab) => void
}) {
  const profile = useQuery(queries.auth.profile())
  const user = profile.data?.data
  const list = useQuery(adminEventQueries.list(user?.id))
  const error = profile.error ?? list.error
  const event = list.data?.find((item) => item.id === eventId)

  if (error) {
    return (
      <main className="mx-auto grid w-full max-w-6xl min-w-0 gap-4 py-3 md:px-5 md:py-6">
        <p
          role="alert"
          className="rounded-lg border border-destructive p-4 text-sm text-destructive"
        >
          {axiosErrorMessage(error)}
        </p>
        <div>
          <Button asChild variant="outline" size="sm">
            <Link to="/dashboard">
              <ArrowLeft />
              Kembali ke Acara saya
            </Link>
          </Button>
        </div>
      </main>
    )
  }

  if (profile.isPending || list.isPending) {
    return (
      <main className="mx-auto grid w-full max-w-6xl min-w-0 gap-4 py-3 md:px-5 md:py-6">
        <p role="status" className="text-sm text-muted-foreground">
          Memuat detail acara…
        </p>
      </main>
    )
  }

  if (!event) {
    return (
      <main className="mx-auto grid w-full max-w-6xl min-w-0 gap-4 py-3 md:px-5 md:py-6">
        <div className="grid justify-items-start gap-3 rounded-xl border border-dashed p-8">
          <h1 className="text-lg font-semibold">Acara tidak ditemukan</h1>
          <p className="text-sm text-muted-foreground">
            Acara ini tidak ada atau Anda tidak memiliki akses ke sana.
          </p>
          <Button asChild variant="outline" size="sm">
            <Link to="/dashboard">
              <ArrowLeft />
              Kembali ke Acara saya
            </Link>
          </Button>
        </div>
      </main>
    )
  }

  const isManager = event.role === 'manager'
  const allowedTabs = getAllowedTabs(isManager, event.consumption_enabled)
  const fallbackTab: EventDetailTab = isManager ? 'summary' : 'checkin'
  const activeTab: EventDetailTab = tab && allowedTabs.includes(tab) ? tab : fallbackTab

  return (
    <main className="mx-auto grid w-full max-w-6xl min-w-0 gap-5 py-3 md:px-5 md:py-6">
      <EventDetailHeader event={event} onOpenCheckIn={() => onTabChange('checkin')} />

      <Tabs
        value={activeTab}
        onValueChange={(value) => {
          if (allowedTabs.includes(value as EventDetailTab)) {
            onTabChange(value as EventDetailTab)
          }
        }}
        className="min-w-0 gap-4"
      >
        <div className="overflow-x-auto pb-1">
          <TabsList>
            {isManager && (
              <TabsTrigger value="summary">
                <BarChart3 />
                Ringkasan
              </TabsTrigger>
            )}
            {isManager && (
              <TabsTrigger value="attendees">
                <Users />
                Peserta{event.pending_approvals ? ` (${event.pending_approvals})` : ''}
              </TabsTrigger>
            )}
            <TabsTrigger value="checkin">
              <ScanLine />
              Check-in
            </TabsTrigger>
            {(isManager || event.consumption_enabled) && (
              <TabsTrigger value="content">
                <FileText />
                Konten
              </TabsTrigger>
            )}
            {isManager && (
              <TabsTrigger value="team">
                <UsersRound />
                Tim &amp; Komunikasi
              </TabsTrigger>
            )}
          </TabsList>
        </div>

        {isManager && (
          <TabsContent value="summary">
            <EventSummaryTab event={event} />
          </TabsContent>
        )}
        {isManager && (
          <TabsContent value="attendees">
            <EventAttendeesTab event={event} />
          </TabsContent>
        )}
        <TabsContent value="checkin">
          <EventCheckInTab event={event} />
        </TabsContent>
        {(isManager || event.consumption_enabled) && (
          <TabsContent value="content">
            <EventContentTab event={event} isManager={isManager} />
          </TabsContent>
        )}
        {isManager && (
          <TabsContent value="team">
            <EventTeamTab event={event} />
          </TabsContent>
        )}
      </Tabs>
    </main>
  )
}
