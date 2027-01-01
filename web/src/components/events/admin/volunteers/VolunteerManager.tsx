import { useState } from 'react'

import { FilterButtons } from '@/components/block/common/filter-buttons'
import { VolunteerListTab } from '@/components/events/admin/volunteers/VolunteerListTab'
import { VolunteerShiftTab } from '@/components/events/admin/volunteers/VolunteerShiftTab'
import type { ManagedEvent } from '@/lib/api/models/admin-event'

type Tab = 'volunteers' | 'shifts'

export function VolunteerManager({ event }: { event: ManagedEvent }) {
  const [tab, setTab] = useState<Tab>('volunteers')

  return (
    <div className="flex flex-col gap-5 px-5 pb-6">
      <FilterButtons
        label="Bagian relawan"
        className="border-b pb-3"
        active={tab}
        onSelect={setTab}
        items={[
          ['volunteers', 'Daftar Relawan'],
          ['shifts', 'Jadwal Giliran'],
        ]}
      />

      {tab === 'volunteers' && <VolunteerListTab event={event} />}
      {tab === 'shifts' && <VolunteerShiftTab event={event} />}
    </div>
  )
}
