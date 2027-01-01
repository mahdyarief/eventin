import {
  Ban,
  Check,
  History,
  IdCard,
  Mail,
  MessageCircle,
  MoreHorizontal,
  Pencil,
  X,
} from 'lucide-react'

import EmptyState from '@/components/block/common/empty-state'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import type { ManagedEvent } from '@/lib/api/models/admin-event'
import type { Attendee, AttendeeStatus, RSVPStatus } from '@/lib/api/models/attendee'
import { formatEventSchedule } from '@/lib/event-date'
import { formatPrice } from '@/lib/price'
import {
  buildTicketShareUrl,
  buildWhatsAppShareUrl,
  DEFAULT_WHATSAPP_TEMPLATE,
  renderWhatsAppTemplate,
} from '@/lib/whatsapp'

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

interface AttendeeActionsMenuProps {
  attendee: Attendee
  event: ManagedEvent
  whatsappTemplate?: string
  locked: boolean
  isBusy: boolean
  printingBadgeId?: string
  onEdit: (attendee: Attendee) => void
  onResend: (attendee: Attendee) => void
  onRevoke: (attendee: Attendee) => void
  onApprove: (attendee: Attendee) => void
  onReject: (attendee: Attendee) => void
  onCorrectCheckIn: (attendee: Attendee) => void
  onPrintBadge?: (attendee: Attendee) => void
}

function AttendeeActionsMenu({
  attendee,
  event,
  whatsappTemplate,
  locked,
  isBusy,
  printingBadgeId,
  onEdit,
  onResend,
  onRevoke,
  onApprove,
  onReject,
  onCorrectCheckIn,
  onPrintBadge,
}: AttendeeActionsMenuProps) {
  const isPending = attendee.status === 'pending'
  const isChecked = attendee.status === 'checked_in' || attendee.status === 'checked_out'
  const hasTicketActions = attendee.status !== 'pending' && attendee.status !== 'rejected'
  const canShareOrPrint = hasTicketActions && attendee.status !== 'revoked'
  const hasDestructive = isPending || hasTicketActions

  const waHref = canShareOrPrint
    ? buildWhatsAppShareUrl(
        attendee.phone,
        renderWhatsAppTemplate(whatsappTemplate?.trim() || DEFAULT_WHATSAPP_TEMPLATE, {
          name: attendee.name,
          event: event.title,
          time: formatEventSchedule(event),
          location: event.location,
          price: formatPrice(event.price),
          session: attendee.session_title,
          gate: attendee.assigned_gate || attendee.gate || event.gate,
          ticket_url: buildTicketShareUrl(event.slug),
        }),
      )
    : ''

  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <Button
          variant="ghost"
          size="sm"
          className="px-2"
          disabled={isBusy}
          aria-label={`Menu aksi untuk ${attendee.name}`}
        >
          <MoreHorizontal />
        </Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end" className="w-52">
        <DropdownMenuGroup>
          {isPending && (
            <DropdownMenuItem disabled={isBusy} onSelect={() => onApprove(attendee)}>
              <Check />
              Setujui
            </DropdownMenuItem>
          )}
          {isChecked && (
            <DropdownMenuItem disabled={isBusy} onSelect={() => onCorrectCheckIn(attendee)}>
              <History />
              Koreksi kehadiran
            </DropdownMenuItem>
          )}
          <DropdownMenuItem disabled={isBusy} onSelect={() => onEdit(attendee)}>
            <Pencil />
            Ubah
          </DropdownMenuItem>
        </DropdownMenuGroup>

        {hasTicketActions && (
          <>
            <DropdownMenuSeparator />
            <DropdownMenuGroup>
              {canShareOrPrint && onPrintBadge && (
                <DropdownMenuItem
                  disabled={isBusy || printingBadgeId === attendee.id}
                  onSelect={() => onPrintBadge(attendee)}
                >
                  <IdCard />
                  Tanda nama
                </DropdownMenuItem>
              )}
              {canShareOrPrint && (
                <DropdownMenuItem asChild>
                  <a href={waHref} target="_blank" rel="noopener noreferrer">
                    <MessageCircle />
                    Kirim via WhatsApp
                  </a>
                </DropdownMenuItem>
              )}
              <DropdownMenuItem disabled={locked || isBusy} onSelect={() => onResend(attendee)}>
                <Mail />
                Kirim ulang tiket
              </DropdownMenuItem>
            </DropdownMenuGroup>
          </>
        )}

        {hasDestructive && (
          <>
            <DropdownMenuSeparator />
            <DropdownMenuGroup>
              {isPending && (
                <DropdownMenuItem
                  variant="destructive"
                  disabled={isBusy}
                  onSelect={() => onReject(attendee)}
                >
                  <X />
                  Tolak
                </DropdownMenuItem>
              )}
              {hasTicketActions && (
                <DropdownMenuItem
                  variant="destructive"
                  disabled={locked || isBusy}
                  onSelect={() => onRevoke(attendee)}
                >
                  <Ban />
                  Cabut tiket
                </DropdownMenuItem>
              )}
            </DropdownMenuGroup>
          </>
        )}
      </DropdownMenuContent>
    </DropdownMenu>
  )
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
      <EmptyState framed title="Tidak ada peserta yang sesuai dengan pencarian atau filter ini" />
    )
  }

  const selectableIds = attendees
    .filter((attendee) => attendee.status === 'not_checked_in')
    .map((attendee) => attendee.id)
  const selectedCount = selectableIds.filter((id) => selectedIds.has(id)).length
  const headerChecked = headerCheckState(selectedCount, selectableIds.length)

  return (
    <Table className="min-w-[48rem]">
      <TableHeader>
        <TableRow>
          <TableHead className="w-10">
            <Checkbox
              checked={headerChecked}
              disabled={selectableIds.length === 0}
              aria-label="Pilih semua peserta yang belum hadir"
              onCheckedChange={() => onToggleAll(selectableIds)}
            />
          </TableHead>
          <TableHead className="min-w-[240px]">Peserta</TableHead>
          <TableHead>WhatsApp</TableHead>
          <TableHead>Status</TableHead>
          <TableHead>RSVP</TableHead>
          <TableHead>Check-in</TableHead>
          <TableHead sticky className="w-16 text-right">
            Aksi
          </TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        {attendees.map((attendee) => {
          const meta = statusMeta[attendee.status]
          const locked = attendee.status !== 'not_checked_in'
          const isBusy = busyId === attendee.id
          const isChecked = selectedIds.has(attendee.id)
          return (
            <TableRow key={attendee.id} className="align-top hover:bg-muted/20">
              <TableCell>
                <Checkbox
                  checked={isChecked}
                  disabled={locked || isBusy}
                  aria-label={`Pilih ${attendee.name}`}
                  onCheckedChange={() => onToggleOne(attendee.id)}
                />
              </TableCell>
              <TableCell className="min-w-[240px]">
                <div className="flex flex-wrap items-center gap-1.5 font-medium">
                  <span>{attendee.name}</span>
                  {attendee.registration_group_id && (
                    <Badge variant="outline" size="sm" className="whitespace-nowrap">
                      Keluarga
                    </Badge>
                  )}
                  {attendee.area === 'ikhwan' && (
                    <Badge variant="outline" size="sm" className="whitespace-nowrap">
                      Ikhwan
                    </Badge>
                  )}
                  {attendee.area === 'akhwat' && (
                    <Badge variant="outline" size="sm" className="whitespace-nowrap">
                      Akhwat
                    </Badge>
                  )}
                </div>
                <div className="text-xs text-muted-foreground break-all">{attendee.email}</div>
                {(attendee.session_title || attendee.assigned_gate) && (
                  <div className="mt-0.5 text-xs text-muted-foreground">
                    {[
                      attendee.session_title && `Sesi: ${attendee.session_title}`,
                      attendee.assigned_gate && `Gerbang: ${attendee.assigned_gate}`,
                    ]
                      .filter(Boolean)
                      .join(' · ')}
                  </div>
                )}
              </TableCell>
              <TableCell className="whitespace-nowrap tabular-nums">
                {attendee.phone || '—'}
              </TableCell>
              <TableCell className="whitespace-nowrap">
                <Badge
                  variant={meta.variant}
                  appearance="light"
                  size="sm"
                  className="whitespace-nowrap"
                >
                  {meta.label}
                </Badge>
                {attendee.cancelled_at && (
                  <div className="mt-0.5 text-xs whitespace-nowrap text-muted-foreground">
                    Batal mandiri
                  </div>
                )}
              </TableCell>
              <TableCell className="whitespace-nowrap">
                <Badge
                  variant={rsvpMeta[attendee.rsvp_status ?? 'pending'].variant}
                  appearance="light"
                  size="sm"
                  className="whitespace-nowrap"
                >
                  {rsvpMeta[attendee.rsvp_status ?? 'pending'].label}
                </Badge>
              </TableCell>
              <TableCell className="text-xs whitespace-nowrap text-muted-foreground">
                <div>{formatCheckInTime(attendee.checked_at, timezone)}</div>
                {attendee.checked_out_at && (
                  <div>Keluar: {formatCheckInTime(attendee.checked_out_at, timezone)}</div>
                )}
                {attendee.gate && <div>Gerbang: {attendee.gate}</div>}
              </TableCell>
              <TableCell sticky className="text-right whitespace-nowrap">
                <AttendeeActionsMenu
                  attendee={attendee}
                  event={event}
                  whatsappTemplate={whatsappTemplate}
                  locked={locked}
                  isBusy={isBusy}
                  printingBadgeId={printingBadgeId}
                  onEdit={onEdit}
                  onResend={onResend}
                  onRevoke={onRevoke}
                  onApprove={onApprove}
                  onReject={onReject}
                  onCorrectCheckIn={onCorrectCheckIn}
                  onPrintBadge={onPrintBadge}
                />
              </TableCell>
            </TableRow>
          )
        })}
      </TableBody>
    </Table>
  )
}
