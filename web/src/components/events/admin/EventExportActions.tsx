import { useMutation } from '@tanstack/react-query'
import { Download, FileArchive, FileDown, IdCard } from 'lucide-react'
import { toast } from 'sonner'

import { downloadBlob } from '@/components/events/admin/download-blob'
import { Button } from '@/components/ui/button'
import { useBadgePrint } from '@/hooks/use-badge-print'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import type { ManagedEvent } from '@/lib/api/models/admin-event'
import { adminEventQueries } from '@/lib/api/queries/admin-events'

export function EventExportActions({
  event,
  title = 'Ekspor & Cetak',
  compact = false,
}: {
  event: ManagedEvent
  title?: string
  compact?: boolean
}) {
  const download = useMutation(adminEventQueries.download())
  const downloadTickets = useMutation(adminEventQueries.downloadTickets())
  const badges = useBadgePrint(event.id, event.slug)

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
    <div
      className={
        compact
          ? 'flex flex-wrap items-center gap-2'
          : 'flex flex-wrap items-center justify-between gap-3 rounded-xl border bg-card px-4 py-3'
      }
    >
      {!compact && (
        <div>
          <h3 className="text-sm font-medium">{title}</h3>
          <p className="text-xs text-muted-foreground">
            Unduh daftar peserta, tiket massal, QR code, atau cetak tanda nama.
          </p>
        </div>
      )}
      <div className="flex flex-wrap items-center gap-2">
        <Button
          variant="outline"
          size="sm"
          disabled={download.isPending}
          onClick={() => exportFile('csv')}
        >
          <Download />
          CSV
        </Button>
        <Button
          variant="outline"
          size="sm"
          disabled={download.isPending}
          onClick={() => exportFile('xlsx')}
        >
          <Download />
          XLSX
        </Button>
        <Button
          variant="outline"
          size="sm"
          disabled={downloadTickets.isPending}
          onClick={() => exportTickets('pdf')}
        >
          <FileDown />
          PDF Tiket
        </Button>
        <Button
          variant="outline"
          size="sm"
          disabled={downloadTickets.isPending}
          onClick={() => exportTickets('zip')}
        >
          <FileArchive />
          ZIP QR
        </Button>
        <Button variant="outline" size="sm" disabled={badges.printingAll} onClick={badges.printAll}>
          <IdCard />
          Badge
        </Button>
      </div>
    </div>
  )
}
