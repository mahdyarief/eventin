import { useState } from 'react'

import { VolunteerListTab } from '@/components/events/admin/volunteers/VolunteerListTab'
import { VolunteerShiftTab } from '@/components/events/admin/volunteers/VolunteerShiftTab'
import { Button } from '@/components/ui/button'
import type { ManagedEvent } from '@/lib/api/models/admin-event'

type Tab = 'volunteers' | 'shifts'

export function VolunteerManager({ event }: { event: ManagedEvent }) {
  const [tab, setTab] = useState<Tab>('volunteers')

  return (
    <div className="flex flex-col gap-5 px-5 pb-6">
      <div className="flex flex-wrap gap-2 border-b pb-3" role="tablist" aria-label="Tab relawan">
        <Button
          role="tab"
          aria-selected={tab === 'volunteers'}
          variant={tab === 'volunteers' ? 'primary' : 'outline'}
          size="sm"
          onClick={() => setTab('volunteers')}
        >
          Daftar Relawan
        </Button>
        <Button
          role="tab"
          aria-selected={tab === 'shifts'}
          variant={tab === 'shifts' ? 'primary' : 'outline'}
          size="sm"
          onClick={() => setTab('shifts')}
        >
          Jadwal Giliran
        </Button>
      </div>

      {tab === 'volunteers' && <VolunteerListTab event={event} />}
      {tab === 'shifts' && <VolunteerShiftTab event={event} />}
    </div>
  )
}
