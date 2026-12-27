import { Ban, Check, History, IdCard, Mail, Pencil, X } from 'lucide-react'

import { WhatsAppShareButton } from '@/components/events/WhatsAppShareButton'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import type { ManagedEvent } from '@/lib/api/models/admin-event'
import type { Attendee, AttendeeStatus, RSVPStatus } from '@/lib/api/models/attendee'
import { buildEventTimeLabel, buildTicketShareUrl } from '@/lib/whatsapp'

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

const rsvpMeta: Record<
  RSVPStatus,
  { label: string; variant: 'success' | 'secondary' | 'destructive' }
> = {
  pending: { label: 'Belum', variant: 'secondary' },
  attending: { label: 'Hadir', variant: 'success' },
  not_attending: { label: 'Tidak hadir', variant: 'destructive' },
}

interface AttendeeTableProps {
  attendees: Attendee[]
  event: ManagedEvent
  timezone: string
  whatsappTemplate?: string
  busyId?: string
  selectedIds: Set<string>
  onToggleOne: (id: string) => void
  onToggleAll: (ids: string[]) => void
  onEdit: (attendee: Attendee) => void
  onResend: (attendee: Attendee) => void
  onRevoke: (attendee: Attendee) => void
  onApprove: (attendee: Attendee) => void
  onReject: (attendee: Attendee) => void
  onCorrectCheckIn: (attendee: Attendee) => void
  onPrintBadge?: (attendee: Attendee) => void
  printingBadgeId?: string
}

function formatCheckInTime(value: string | null, timezone: string) {
  if (!value) return '—'
  return new Date(value).toLocaleString('id-ID', {
    timeZone: timezone,
    dateStyle: 'medium',
    timeStyle: 'short',
  })
}

function headerCheckState(selectedCount: number, totalCount: number): boolean | 'indeterminate' {
  if (totalCount > 0 && selectedCount === totalCount) return true
  if (selectedCount > 0) return 'indeterminate'
  return false
}

export function AttendeeTable({
  attendees,
  event,
  timezone,
  whatsappTemplate,
  busyId,
  selectedIds,
  onToggleOne,
  onToggleAll,
  onEdit,
  onResend,
  onRevoke,
  onApprove,
  onReject,
  onCorrectCheckIn,
  onPrintBadge,
  printingBadgeId,
}: AttendeeTableProps) {
  if (attendees.length === 0) {
    return (
      <p className="rounded-xl border border-dashed p-8 text-center text-sm text-muted-foreground">
        Tidak ada peserta yang sesuai dengan pencarian atau filter ini.
      </p>
    )
  }

  const selectableIds = attendees
    .filter((attendee) => attendee.status === 'not_checked_in')
    .map((attendee) => attendee.id)
  const selectedCount = selectableIds.filter((id) => selectedIds.has(id)).length
  const headerChecked = headerCheckState(selectedCount, selectableIds.length)

  return (
    <div className="overflow-x-auto rounded-xl border">
      <table className="w-full min-w-[44rem] border-collapse text-left text-sm">
        <thead className="border-b bg-muted/40 text-xs font-medium text-muted-foreground uppercase">
          <tr>
            <th className="w-10 px-4 py-3">
              <Checkbox
                checked={headerChecked}
                disabled={selectableIds.length === 0}
                aria-label="Pilih semua peserta yang belum hadir"
                onCheckedChange={() => onToggleAll(selectableIds)}
              />
            </th>
            <th className="px-4 py-3">Peserta</th>
            <th className="px-4 py-3">WhatsApp</th>
            <th className="px-4 py-3">Status</th>
            <th className="px-4 py-3">RSVP</th>
            <th className="px-4 py-3">Check-in</th>
            <th className="px-4 py-3 text-right">Aksi</th>
          </tr>
        </thead>
        <tbody className="divide-y">
          {attendees.map((attendee) => {
            const meta = statusMeta[attendee.status]
            const locked = attendee.status !== 'not_checked_in'
            const isBusy = busyId === attendee.id
            const isChecked = selectedIds.has(attendee.id)
            return (
              <tr key={attendee.id} className="align-top hover:bg-muted/20">
                <td className="px-4 py-3">
                  <Checkbox
                    checked={isChecked}
                    disabled={locked || isBusy}
                    aria-label={`Pilih ${attendee.name}`}
                    onCheckedChange={() => onToggleOne(attendee.id)}
                  />
                </td>
                <td className="px-4 py-3">
                  <div className="flex flex-wrap items-center gap-1.5 font-medium wrap-anywhere">
                    <span>{attendee.name}</span>
                    {attendee.registration_group_id && (
                      <Badge variant="outline" size="sm">
                        Keluarga
                      </Badge>
                    )}
                    {attendee.area === 'ikhwan' && (
                      <Badge variant="outline" size="sm">
                        Ikhwan
                      </Badge>
                    )}
                    {attendee.area === 'akhwat' && (
                      <Badge variant="outline" size="sm">
                        Akhwat
                      </Badge>
                    )}
                  </div>
                  <div className="text-xs text-muted-foreground wrap-anywhere">
                    {attendee.email}
                  </div>
                  {(attendee.session_title || attendee.assigned_gate) && (
                    <div className="mt-0.5 text-xs text-muted-foreground wrap-anywhere">
                      {[
                        attendee.session_title && `Sesi: ${attendee.session_title}`,
                        attendee.assigned_gate && `Gerbang: ${attendee.assigned_gate}`,
                      ]
                        .filter(Boolean)
                        .join(' · ')}
                    </div>
                  )}
                </td>
                <td className="px-4 py-3 tabular-nums">{attendee.phone || '—'}</td>
                <td className="px-4 py-3">
                  <Badge variant={meta.variant} appearance="light" size="sm">
                    {meta.label}
                  </Badge>
                  {attendee.cancelled_at && (
                    <div className="mt-0.5 text-[11px] text-muted-foreground">Batal mandiri</div>
                  )}
                </td>
                <td className="px-4 py-3">
                  <Badge
                    variant={rsvpMeta[attendee.rsvp_status ?? 'pending'].variant}
                    appearance="light"
                    size="sm"
                  >
                    {rsvpMeta[attendee.rsvp_status ?? 'pending'].label}
                  </Badge>
                </td>
                <td className="px-4 py-3 text-xs text-muted-foreground">
                  <div>{formatCheckInTime(attendee.checked_at, timezone)}</div>
                  {attendee.checked_out_at && (
                    <div>Keluar: {formatCheckInTime(attendee.checked_out_at, timezone)}</div>
                  )}
                  {attendee.gate && <div>Gerbang: {attendee.gate}</div>}
                </td>
                <td className="px-4 py-3">
                  <div className="flex justify-end gap-1">
                    {attendee.status === 'pending' && (
                      <>
                        <Button
                          variant="ghost"
                          size="sm"
                          className="text-teal-700 hover:text-teal-800"
                          disabled={isBusy}
                          aria-label={`Setujui ${attendee.name}`}
                          onClick={() => onApprove(attendee)}
                        >
                          <Check />
                          Setujui
                        </Button>
                        <Button
                          variant="ghost"
                          size="sm"
                          className="text-destructive hover:text-destructive"
                          disabled={isBusy}
                          aria-label={`Tolak ${attendee.name}`}
                          onClick={() => onReject(attendee)}
                        >
                          <X />
                          Tolak
                        </Button>
                      </>
                    )}
                    {(attendee.status === 'checked_in' || attendee.status === 'checked_out') && (
                      <Button
                        variant="ghost"
                        size="sm"
                        disabled={isBusy}
                        aria-label={`Koreksi kehadiran ${attendee.name}`}
                        onClick={() => onCorrectCheckIn(attendee)}
                      >
                        <History />
                        Koreksi
                      </Button>
                    )}
                    <Button
                      variant="ghost"
                      size="sm"
                      disabled={isBusy}
                      aria-label={`Ubah ${attendee.name}`}
                      onClick={() => onEdit(attendee)}
                    >
                      <Pencil />
                      Ubah
                    </Button>
                    {attendee.status !== 'pending' && attendee.status !== 'rejected' && (
                      <>
                        {attendee.status !== 'revoked' && onPrintBadge && (
                          <Button
                            variant="ghost"
                            size="sm"
                            disabled={isBusy || printingBadgeId === attendee.id}
                            aria-label={`Cetak tanda nama ${attendee.name}`}
                            onClick={() => onPrintBadge(attendee)}
                          >
                            <IdCard />
                            Tanda nama
                          </Button>
                        )}
                        {attendee.status !== 'revoked' && (
                          <WhatsAppShareButton
                            phone={attendee.phone}
                            template={whatsappTemplate}
                            variant="ghost"
                            size="sm"
                            label="WA"
                            ariaLabel={`Bagikan ke WhatsApp untuk ${attendee.name}`}
                            data={{
                              name: attendee.name,
                              event: event.title,
                              time: buildEventTimeLabel(event.starts_at, timezone),
                              location: event.location,
                              session: attendee.session_title,
                              gate: attendee.assigned_gate || attendee.gate || event.gate,
                              ticket_url: buildTicketShareUrl(event.slug),
                            }}
                          />
                        )}
                        <Button
                          variant="ghost"
                          size="sm"
                          disabled={locked || isBusy}
                          aria-label={`Kirim ulang tiket ${attendee.name}`}
                          onClick={() => onResend(attendee)}
                        >
                          <Mail />
                          Kirim ulang
                        </Button>
                        <Button
                          variant="ghost"
                          size="sm"
                          className="text-destructive hover:text-destructive"
                          disabled={locked || isBusy}
                          aria-label={`Cabut tiket ${attendee.name}`}
                          onClick={() => onRevoke(attendee)}
                        >
                          <Ban />
                          Cabut
                        </Button>
                      </>
                    )}
                  </div>
                </td>
              </tr>
            )
          })}
        </tbody>
      </table>
    </div>
  )
}
