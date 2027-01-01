import { useQuery } from '@tanstack/react-query'
import { CalendarDays } from 'lucide-react'

import { LoadingState } from '@/components/block/common/loading-state'
import { Badge } from '@/components/ui/badge'
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from '@/components/ui/sheet'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import type { AttendeeStatus } from '@/lib/api/models/attendee'
import { attendeeQueries } from '@/lib/api/queries/attendees'
import { formatEventSchedule } from '@/lib/event-date'

const statusMeta: Record<
  AttendeeStatus,
  { label: string; variant: 'success' | 'secondary' | 'destructive' | 'warning' }
> = {
  checked_in: { label: 'Hadir', variant: 'success' },
  checked_out: { label: 'Check-out', variant: 'secondary' },
  not_checked_in: { label: 'Belum hadir', variant: 'secondary' },
  revoked: { label: 'Dibatalkan', variant: 'destructive' },
  pending: { label: 'Menunggu', variant: 'warning' },
  rejected: { label: 'Ditolak', variant: 'destructive' },
}

function formatDateTime(value: string, timezone: string) {
  return new Date(value).toLocaleString('id-ID', {
    timeZone: timezone,
    dateStyle: 'medium',
    timeStyle: 'short',
  })
}

interface AttendeeHistorySheetProps {
  email?: string
  onClose: () => void
}

export function AttendeeHistorySheet({ email, onClose }: AttendeeHistorySheetProps) {
  const history = useQuery({
    ...attendeeQueries.history(email ?? ''),
    enabled: Boolean(email),
  })

  if (!email) return null

  return (
    <Sheet
      open
      onOpenChange={(open) => {
        if (!open) onClose()
      }}
    >
      <SheetContent size="lg" className="overflow-y-auto data-[side=right]:w-full">
        <SheetHeader className="border-b px-5 py-5 pr-14">
          <SheetTitle className="text-xl">{history.data?.name || 'Riwayat jamaah'}</SheetTitle>
          <SheetDescription className="wrap-anywhere">
            {email}
            {history.data?.phone ? ` · ${history.data.phone}` : ''}
          </SheetDescription>
        </SheetHeader>

        <div className="grid gap-4 p-5">
          {history.isPending && <LoadingState label="Memuat riwayat acara…" />}
          {history.error && (
            <p
              role="alert"
              className="rounded-lg border border-destructive p-4 text-sm text-destructive"
            >
              {axiosErrorMessage(history.error)}
            </p>
          )}
          {history.data?.registrations.map((reg) => {
            const meta = statusMeta[reg.status]
            return (
              <article key={reg.id} className="grid gap-2 rounded-xl border p-4">
                <div className="flex flex-wrap items-start justify-between gap-2">
                  <div className="min-w-0">
                    <h3 className="font-semibold wrap-anywhere">{reg.event_title}</h3>
                    <p className="mt-1 flex items-center gap-1.5 text-xs text-muted-foreground">
                      <CalendarDays className="size-3.5 shrink-0" />
                      {formatEventSchedule(reg)}
                    </p>
                  </div>
                  <Badge variant={meta.variant} appearance="light" size="sm">
                    {meta.label}
                  </Badge>
                </div>
                <dl className="grid gap-1 text-xs text-muted-foreground sm:grid-cols-2">
                  <div>
                    <dt className="inline font-medium text-foreground">Terdaftar: </dt>
                    <dd className="inline">{formatDateTime(reg.created_at, reg.timezone)}</dd>
                  </div>
                  <div>
                    <dt className="inline font-medium text-foreground">Check-in: </dt>
                    <dd className="inline">
                      {reg.checked_at ? formatDateTime(reg.checked_at, reg.timezone) : '—'}
                      {reg.gate ? ` (${reg.gate})` : ''}
                    </dd>
                  </div>
                </dl>
              </article>
            )
          })}
        </div>
      </SheetContent>
    </Sheet>
  )
}
