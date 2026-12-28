import { HandHeart, Mail, MessageCircle, ShieldCheck } from 'lucide-react'
import { useState } from 'react'

import { AttendanceMonitorPanel } from '@/components/events/admin/AttendanceMonitorPanel'
import AttendeeManager from '@/components/events/admin/attendees/AttendeeManager'
import CheckIn from '@/components/events/admin/CheckIn'
import { EventEmailTemplateEditor } from '@/components/events/admin/EmailTemplateEditor'
import { EventConsumptionPanel } from '@/components/events/admin/EventConsumptionPanel'
import { EventExportActions } from '@/components/events/admin/EventExportActions'
import EventForm from '@/components/events/admin/EventForm'
import { EventFormBuilder } from '@/components/events/admin/EventFormBuilder'
import { EventMaterialsPanel } from '@/components/events/admin/EventMaterialsPanel'
import { EventReportsPanel } from '@/components/events/admin/EventReportsPanel'
import { EventSessionsEditor } from '@/components/events/admin/EventSessionsEditor'
import { InviteManager } from '@/components/events/admin/InviteManager'
import StaffForm from '@/components/events/admin/StaffForm'
import { VolunteerManager } from '@/components/events/admin/volunteers/VolunteerManager'
import { WaitlistManager } from '@/components/events/admin/WaitlistManager'
import { EventWhatsAppTemplateEditor } from '@/components/events/admin/WhatsAppTemplateEditor'
import { Button } from '@/components/ui/button'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import type { ManagedEvent } from '@/lib/api/models/admin-event'

function SubTabBar<T extends string>({
  items,
  active,
  onSelect,
  label,
}: {
  items: ReadonlyArray<readonly [T, string]>
  active: T
  onSelect: (value: T) => void
  label: string
}) {
  return (
    <div className="flex flex-wrap gap-1.5" role="tablist" aria-label={label}>
      {items.map(([value, title]) => (
        <Button
          key={value}
          type="button"
          role="tab"
          aria-selected={active === value}
          variant={active === value ? 'primary' : 'outline'}
          size="sm"
          onClick={() => onSelect(value)}
        >
          {title}
        </Button>
      ))}
    </div>
  )
}

const noop = () => {}

export function EventSummaryTab({ event }: { event: ManagedEvent }) {
  return (
    <div className="grid gap-5">
      <EventExportActions event={event} title="Aksi cepat ekspor" />
      <section className="overflow-hidden rounded-xl border bg-card">
        <div className="border-b px-5 py-3">
          <h2 className="text-sm font-semibold">Laporan &amp; statistik</h2>
        </div>
        <div className="pt-4">
          <EventReportsPanel event={event} />
        </div>
      </section>
      <section className="overflow-hidden rounded-xl border bg-card">
        <div className="border-b px-5 py-3">
          <h2 className="text-sm font-semibold">Monitor kehadiran</h2>
        </div>
        <div className="pt-4">
          <AttendanceMonitorPanel event={event} />
        </div>
      </section>
    </div>
  )
}

export function EventAttendeesTab({ event }: { event: ManagedEvent }) {
  const [sub, setSub] = useState<'list' | 'waitlist' | 'invites'>('list')
  const waitlistLabel = event.waitlist_waiting ? `Antrean (${event.waitlist_waiting})` : 'Antrean'
  const attendeeLabel = event.pending_approvals
    ? `Daftar peserta (${event.pending_approvals})`
    : 'Daftar peserta'

  return (
    <div className="grid gap-4">
      <SubTabBar
        label="Bagian peserta"
        active={sub}
        onSelect={setSub}
        items={[
          ['list', attendeeLabel],
          ['waitlist', waitlistLabel],
          ['invites', 'Undangan'],
        ]}
      />
      <div className="overflow-hidden rounded-xl border bg-card pt-4">
        {sub === 'list' && <AttendeeManager event={event} />}
        {sub === 'waitlist' && <WaitlistManager event={event} />}
        {sub === 'invites' && <InviteManager event={event} />}
      </div>
    </div>
  )
}

export function EventCheckInTab({ event }: { event: ManagedEvent }) {
  return (
    <div className="overflow-hidden rounded-xl border bg-card pt-4">
      <CheckIn event={event} />
    </div>
  )
}

export function EventContentTab({ event, isManager }: { event: ManagedEvent; isManager: boolean }) {
  const [sub, setSub] = useState<'edit' | 'sessions' | 'materials' | 'form' | 'consumption'>(
    isManager ? 'edit' : 'consumption',
  )
  const items = isManager
    ? ([
        ['edit', 'Edit acara'],
        ['sessions', 'Rundown'],
        ['materials', 'Materi'],
        ['form', 'Formulir'],
        ['consumption', 'Konsumsi'],
      ] as const)
    : ([['consumption', 'Konsumsi']] as const)

  return (
    <Tabs
      value={sub}
      onValueChange={(value) => setSub(value as typeof sub)}
      className="min-w-0 gap-4"
    >
      <div className="overflow-x-auto pb-1">
        <TabsList aria-label="Bagian konten acara">
          {items.map(([value, title]) => (
            <TabsTrigger key={value} value={value}>
              {title}
            </TabsTrigger>
          ))}
        </TabsList>
      </div>
      <div className="rounded-xl border bg-card">
        {isManager && (
          <TabsContent value="edit">
            <EventForm event={event} onDone={noop} />
          </TabsContent>
        )}
        {isManager && (
          <TabsContent value="sessions" className="pt-5">
            <EventSessionsEditor event={event} onDone={noop} />
          </TabsContent>
        )}
        {isManager && (
          <TabsContent value="materials" className="pt-5">
            <EventMaterialsPanel event={event} />
          </TabsContent>
        )}
        {isManager && (
          <TabsContent value="form" className="pt-5">
            <EventFormBuilder event={event} onDone={noop} />
          </TabsContent>
        )}
        <TabsContent value="consumption" className="pt-5">
          <EventConsumptionPanel event={event} />
        </TabsContent>
      </div>
    </Tabs>
  )
}

export function EventTeamTab({ event }: { event: ManagedEvent }) {
  return (
    <Tabs defaultValue="staff" className="min-w-0 gap-4">
      <div className="overflow-x-auto pb-1">
        <TabsList aria-label="Bagian tim dan komunikasi">
          <TabsTrigger value="staff">
            <ShieldCheck />
            Panitia
          </TabsTrigger>
          <TabsTrigger value="volunteers">
            <HandHeart />
            Relawan
          </TabsTrigger>
          <TabsTrigger value="whatsapp">
            <MessageCircle />
            Templat WA
          </TabsTrigger>
          <TabsTrigger value="email">
            <Mail />
            Email
          </TabsTrigger>
        </TabsList>
      </div>
      <TabsContent value="staff">
        <div className="overflow-hidden rounded-xl border bg-card pt-5">
          <StaffForm eventId={event.id} onDone={noop} />
        </div>
      </TabsContent>
      <TabsContent value="volunteers">
        <div className="overflow-hidden rounded-xl border bg-card pt-5">
          <VolunteerManager event={event} />
        </div>
      </TabsContent>
      <TabsContent value="whatsapp">
        <div className="overflow-hidden rounded-xl border bg-card pt-5">
          <EventWhatsAppTemplateEditor eventId={event.id} />
        </div>
      </TabsContent>
      <TabsContent value="email">
        <div className="overflow-hidden rounded-xl border bg-card pt-5">
          <EventEmailTemplateEditor eventId={event.id} />
        </div>
      </TabsContent>
    </Tabs>
  )
}
