import {
  Archive,
  Ban,
  BarChart3,
  BookOpen,
  Clock,
  Copy,
  Download,
  FileArchive,
  FileDown,
  HeartHandshake,
  IdCard,
  Link2,
  ListChecks,
  ListOrdered,
  Mail,
  MessageCircle,
  MoreHorizontal,
  Pencil,
  Trash2,
  UserRoundPlus,
  Utensils,
} from 'lucide-react'

import type { DashboardPanel } from '@/components/events/admin/EventCard'
import type { LifecycleAction } from '@/components/events/admin/EventLifecycleDialog'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import type { ManagedEvent } from '@/lib/api/models/admin-event'

type EventCardActionsMenuProps = {
  event: ManagedEvent
  open: (panel: DashboardPanel) => void
  onDuplicate: () => void
  onLifecycle: (action: LifecycleAction) => void
  onExport: (format: 'csv' | 'xlsx') => void
  onExportTickets: (format: 'pdf' | 'zip') => void
  onPrintBadges: () => void
  exporting: boolean
  exportingTickets: boolean
  printingBadges: boolean
  canCancel: boolean
  canArchive: boolean
  canDeleteDraft: boolean
}

export function EventCardActionsMenu({
  event,
  open,
  onDuplicate,
  onLifecycle,
  onExport,
  onExportTickets,
  onPrintBadges,
  exporting,
  exportingTickets,
  printingBadges,
  canCancel,
  canArchive,
  canDeleteDraft,
}: EventCardActionsMenuProps) {
  const hasLifecycleActions = canArchive || canCancel || canDeleteDraft

  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <Button variant="ghost" size="sm" className="px-2" aria-label="Menu aksi lainnya">
          <MoreHorizontal />
        </Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="start" className="w-56">
        <DropdownMenuGroup>
          <DropdownMenuLabel>Operasional</DropdownMenuLabel>
          <DropdownMenuItem onSelect={() => open({ mode: 'reports', id: event.id })}>
            <BarChart3 />
            Laporan
          </DropdownMenuItem>
          <DropdownMenuItem onSelect={() => open({ mode: 'consumption', id: event.id })}>
            <Utensils />
            Konsumsi
          </DropdownMenuItem>
          <DropdownMenuItem onSelect={() => open({ mode: 'invites', id: event.id })}>
            <Link2 />
            Undangan
          </DropdownMenuItem>
          <DropdownMenuItem onSelect={() => open({ mode: 'waitlist', id: event.id })}>
            <Clock />
            Antrean{event.waitlist_waiting ? ` (${event.waitlist_waiting})` : ''}
          </DropdownMenuItem>
        </DropdownMenuGroup>

        <DropdownMenuSeparator />

        <DropdownMenuGroup>
          <DropdownMenuLabel>Konten</DropdownMenuLabel>
          <DropdownMenuItem onSelect={() => open({ mode: 'edit', id: event.id })}>
            <Pencil />
            Ubah
          </DropdownMenuItem>
          <DropdownMenuItem onSelect={() => open({ mode: 'sessions', id: event.id })}>
            <ListOrdered />
            Rundown
          </DropdownMenuItem>
          <DropdownMenuItem onSelect={() => open({ mode: 'materials', id: event.id })}>
            <BookOpen />
            Materi
          </DropdownMenuItem>
          <DropdownMenuItem onSelect={() => open({ mode: 'form', id: event.id })}>
            <ListChecks />
            Formulir
          </DropdownMenuItem>
          <DropdownMenuItem onSelect={onDuplicate}>
            <Copy />
            Duplikasi
          </DropdownMenuItem>
        </DropdownMenuGroup>

        <DropdownMenuSeparator />

        <DropdownMenuGroup>
          <DropdownMenuLabel>Tim</DropdownMenuLabel>
          <DropdownMenuItem onSelect={() => open({ mode: 'staff', id: event.id })}>
            <UserRoundPlus />
            Panitia
          </DropdownMenuItem>
          <DropdownMenuItem onSelect={() => open({ mode: 'volunteers', id: event.id })}>
            <HeartHandshake />
            Relawan
          </DropdownMenuItem>
        </DropdownMenuGroup>

        <DropdownMenuSeparator />

        <DropdownMenuGroup>
          <DropdownMenuLabel>Komunikasi</DropdownMenuLabel>
          <DropdownMenuItem onSelect={() => open({ mode: 'whatsapp', id: event.id })}>
            <MessageCircle />
            Templat WA
          </DropdownMenuItem>
          <DropdownMenuItem onSelect={() => open({ mode: 'email', id: event.id })}>
            <Mail />
            Email
          </DropdownMenuItem>
        </DropdownMenuGroup>

        <DropdownMenuSeparator />

        <DropdownMenuGroup>
          <DropdownMenuLabel>Ekspor &amp; Cetak</DropdownMenuLabel>
          <DropdownMenuItem disabled={exporting} onSelect={() => onExport('csv')}>
            <Download />
            CSV
          </DropdownMenuItem>
          <DropdownMenuItem disabled={exporting} onSelect={() => onExport('xlsx')}>
            <Download />
            XLSX
          </DropdownMenuItem>
          <DropdownMenuItem disabled={exportingTickets} onSelect={() => onExportTickets('pdf')}>
            <FileDown />
            PDF Tiket
          </DropdownMenuItem>
          <DropdownMenuItem disabled={exportingTickets} onSelect={() => onExportTickets('zip')}>
            <FileArchive />
            ZIP QR
          </DropdownMenuItem>
          <DropdownMenuItem disabled={printingBadges} onSelect={onPrintBadges}>
            <IdCard />
            Cetak Tanda Nama
          </DropdownMenuItem>
        </DropdownMenuGroup>

        {hasLifecycleActions && (
          <>
            <DropdownMenuSeparator />
            <DropdownMenuGroup>
              <DropdownMenuLabel>Status</DropdownMenuLabel>
              {canArchive && (
                <DropdownMenuItem variant="destructive" onSelect={() => onLifecycle('archive')}>
                  <Archive />
                  Arsipkan
                </DropdownMenuItem>
              )}
              {canCancel && (
                <DropdownMenuItem variant="destructive" onSelect={() => onLifecycle('cancel')}>
                  <Ban />
                  Batalkan
                </DropdownMenuItem>
              )}
              {canDeleteDraft && (
                <DropdownMenuItem variant="destructive" onSelect={() => onLifecycle('delete')}>
                  <Trash2 />
                  Hapus draf
                </DropdownMenuItem>
              )}
            </DropdownMenuGroup>
          </>
        )}
      </DropdownMenuContent>
    </DropdownMenu>
  )
}
