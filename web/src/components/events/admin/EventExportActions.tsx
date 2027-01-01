import { useMutation } from '@tanstack/react-query'
import {
  ChevronDown,
  Download,
  FileArchive,
  FileDown,
  IdCard,
  RefreshCw,
  Upload,
} from 'lucide-react'
import { toast } from 'sonner'

import { downloadBlob } from '@/components/events/admin/download-blob'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { useBadgePrint } from '@/hooks/use-badge-print'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import type { ManagedEvent } from '@/lib/api/models/admin-event'
import { adminEventQueries } from '@/lib/api/queries/admin-events'

interface EventExportMenuProps {
  event: ManagedEvent
  label?: string
  onImport?: () => void
  onRefresh?: () => void
  isRefreshing?: boolean
  align?: 'start' | 'end'
}

export function EventExportMenu({
  event,
  label = 'Ekspor',
  onImport,
  onRefresh,
  isRefreshing = false,
  align = 'end',
}: EventExportMenuProps) {
  const download = useMutation(adminEventQueries.download())
  const downloadTickets = useMutation(adminEventQueries.downloadTickets())
  const badges = useBadgePrint(event.id, event.slug)
  const hasExtraActions = Boolean(onImport || onRefresh)

  function exportFile(format: 'csv' | 'xlsx') {
    download.mutate(
      { id: event.id, format },
      {
        onSuccess: (blob) => downloadBlob(blob, `peserta-${event.slug}.${format}`),
        onError: () => toast.error('Gagal mengunduh daftar peserta. Coba lagi.'),
      },
    )
  }

  function exportTickets(format: 'pdf' | 'zip') {
    const filename =
      format === 'pdf' ? `tiket-semua-${event.slug}.pdf` : `qr-tiket-${event.slug}.zip`
    downloadTickets.mutate(
      { id: event.id, format },
      {
        onSuccess: (blob) => downloadBlob(blob, filename),
        onError: (err) => toast.error(axiosErrorMessage(err) || 'Gagal mengunduh tiket massal.'),
      },
    )
  }

  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <Button variant="outline" size="sm" aria-label={`Menu ${label.toLowerCase()}`}>
          <Download />
          {label}
          <ChevronDown />
        </Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align={align} className="w-52">
        <DropdownMenuGroup>
          <DropdownMenuItem disabled={download.isPending} onSelect={() => exportFile('csv')}>
            <Download />
            Ekspor CSV
          </DropdownMenuItem>
          <DropdownMenuItem disabled={download.isPending} onSelect={() => exportFile('xlsx')}>
            <Download />
            Ekspor XLSX
          </DropdownMenuItem>
        </DropdownMenuGroup>

        <DropdownMenuSeparator />
        <DropdownMenuGroup>
          <DropdownMenuItem
            disabled={downloadTickets.isPending}
            onSelect={() => exportTickets('pdf')}
          >
            <FileDown />
            PDF Tiket
          </DropdownMenuItem>
          <DropdownMenuItem
            disabled={downloadTickets.isPending}
            onSelect={() => exportTickets('zip')}
          >
            <FileArchive />
            ZIP QR
          </DropdownMenuItem>
          <DropdownMenuItem disabled={badges.printingAll} onSelect={badges.printAll}>
            <IdCard />
            Cetak tanda nama
          </DropdownMenuItem>
        </DropdownMenuGroup>

        {hasExtraActions && (
          <>
            <DropdownMenuSeparator />
            <DropdownMenuGroup>
              {onImport && (
                <DropdownMenuItem onSelect={onImport}>
                  <Upload />
                  Impor CSV/Excel
                </DropdownMenuItem>
              )}
              {onRefresh && (
                <DropdownMenuItem disabled={isRefreshing} onSelect={onRefresh}>
                  <RefreshCw className={isRefreshing ? 'animate-spin' : ''} />
                  Muat ulang daftar
                </DropdownMenuItem>
              )}
            </DropdownMenuGroup>
          </>
        )}
      </DropdownMenuContent>
    </DropdownMenu>
  )
}

export function EventExportActions({
  event,
  title = 'Ekspor & Cetak',
  compact = false,
}: {
  event: ManagedEvent
  title?: string
  compact?: boolean
}) {
  if (compact) {
    return <EventExportMenu event={event} />
  }

  return (
    <div className="flex flex-wrap items-center justify-between gap-3 rounded-xl border bg-card px-4 py-3">
      <div>
        <h2 className="text-sm font-medium">{title}</h2>
        <p className="text-xs text-muted-foreground">
          Unduh daftar peserta, tiket massal, QR code, atau cetak tanda nama.
        </p>
      </div>
      <EventExportMenu event={event} />
    </div>
  )
}
