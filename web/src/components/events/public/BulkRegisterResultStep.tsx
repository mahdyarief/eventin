import { IconAlertTriangle, IconCheck, IconClock, IconRefresh } from '@tabler/icons-react'
import { Link } from '@tanstack/react-router'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import type { PublicSeriesMeeting } from '@/lib/api/models/portal-series'
import type { FamilyTicketBatch, Ticket } from '@/lib/api/queries/public-events'

import { TicketView } from './ticket-view'

export type BulkResultStatus = 'ticket' | 'pending_approval' | 'full' | 'timeout' | 'failed'

export interface BulkMeetingResult {
  meeting: PublicSeriesMeeting
  status: BulkResultStatus
  message?: string
  ticket?: Ticket
  familyBatch?: FamilyTicketBatch
}

interface BulkRegisterResultStepProps {
  results: BulkMeetingResult[]
  submitting: boolean
  onRetryFailed: () => void
  onClose: () => void
}

function resultBadge(status: BulkResultStatus) {
  switch (status) {
    case 'ticket':
      return <Badge variant="primary">Berhasil</Badge>
    case 'pending_approval':
      return <Badge variant="secondary">Menunggu persetujuan</Badge>
    case 'full':
      return <Badge variant="outline">Kuota penuh</Badge>
    case 'timeout':
      return <Badge variant="outline">Periksa tiket</Badge>
    default:
      return <Badge variant="destructive">Gagal</Badge>
  }
}

function ResultIcon({ status }: { status: BulkResultStatus }) {
  switch (status) {
    case 'ticket':
      return <IconCheck size={18} className="shrink-0 text-[#086451]" aria-hidden />
    case 'pending_approval':
      return <IconClock size={18} className="shrink-0 text-amber-600" aria-hidden />
    default:
      return <IconAlertTriangle size={18} className="shrink-0 text-[#982e10]" aria-hidden />
  }
}

export function BulkRegisterResultStep({
  results,
  submitting,
  onRetryFailed,
  onClose,
}: BulkRegisterResultStepProps) {
  const hasRetryable = results.some((item) => item.status === 'failed')
  const successCount = results.filter((item) => item.status === 'ticket').length
  const hasTimeout = results.some((item) => item.status === 'timeout')

  return (
    <div className="space-y-4">
      <div className="rounded-xl border border-[#d6e2dc] bg-[#f7faf8] p-3 text-sm text-[#163a35]">
        {submitting
          ? 'Memproses pendaftaran per pertemuan secara berurutan…'
          : `Selesai: ${successCount} dari ${results.length} pertemuan menerbitkan tiket. Simpan tiket yang berhasil sebelum menutup jendela ini.`}
      </div>

      {hasTimeout && (
        <p role="alert" className="rounded-lg bg-amber-50 p-3 text-xs text-amber-900">
          Ada permintaan yang melewati batas waktu. Periksa{' '}
          <Link to="/member" className="font-bold underline">
            Tiket saya
          </Link>{' '}
          atau email Anda sebelum mendaftar ulang agar tidak terjadi duplikasi.
        </p>
      )}

      <ul className="space-y-3">
        {results.map((item) => (
          <li
            key={item.meeting.slug}
            className="space-y-3 rounded-xl border border-[#dbe5df] bg-white p-4"
          >
            <div className="flex flex-wrap items-start justify-between gap-2">
              <div className="flex min-w-0 items-start gap-2">
                <ResultIcon status={item.status} />
                <div className="min-w-0">
                  <p className="text-sm font-bold text-[#163a35] wrap-anywhere">
                    P{item.meeting.position} · {item.meeting.title}
                  </p>
                  {item.message && (
                    <p className="mt-0.5 text-xs text-[#526c66] wrap-anywhere">{item.message}</p>
                  )}
                </div>
              </div>
              {resultBadge(item.status)}
            </div>

            {item.status === 'full' && (
              <Button asChild variant="outline" size="sm">
                <Link to="/e/$slug" params={{ slug: item.meeting.slug }}>
                  Buka halaman acara untuk antre
                </Link>
              </Button>
            )}

            {item.status === 'ticket' && item.ticket && <TicketView ticket={item.ticket} />}

            {item.status === 'ticket' && item.familyBatch && (
              <div className="space-y-3">
                {item.familyBatch.tickets.map((ticket, idx) => (
                  <TicketView key={ticket.code || idx} ticket={ticket} />
                ))}
              </div>
            )}
          </li>
        ))}
      </ul>

      <div className="flex flex-wrap justify-end gap-2 pt-2">
        {hasRetryable && !submitting && (
          <Button type="button" variant="outline" onClick={onRetryFailed}>
            <IconRefresh size={16} aria-hidden />
            Ulangi yang gagal
          </Button>
        )}
        <Button type="button" onClick={onClose} disabled={submitting}>
          Tutup
        </Button>
      </div>
    </div>
  )
}
