import { IconAlertTriangle, IconCheck, IconClock, IconEdit, IconRefresh } from '@tabler/icons-react'
import { Link } from '@tanstack/react-router'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Label } from '@/components/ui/label'

import type { BulkMeetingResult, BulkResultStatus } from './bulk-register-helpers'
import { TicketView } from './ticket-view'

interface BulkRegisterResultStepProps {
  results: BulkMeetingResult[]
  submitting: boolean
  reconciledSlugs: Record<string, boolean>
  onToggleReconciled: (slug: string, checked: boolean) => void
  onRetryOne: (slug: string) => void
  onRetryFailed: () => void
  onEditRow: (slug: string) => void
  onClose: () => void
}

function resultBadge(status: BulkResultStatus) {
  switch (status) {
    case 'ticket':
      return (
        <Badge variant="success" appearance="light">
          Berhasil
        </Badge>
      )
    case 'pending_approval':
      return <Badge variant="secondary">Menunggu persetujuan</Badge>
    case 'full':
      return <Badge variant="outline">Kuota penuh</Badge>
    case 'timeout':
      return <Badge variant="outline">Hasil tak diketahui</Badge>
    default:
      return (
        <Badge variant="destructive" appearance="light">
          Gagal pasti
        </Badge>
      )
  }
}

function ResultIcon({ status }: { status: BulkResultStatus }) {
  switch (status) {
    case 'ticket':
      return <IconCheck size={18} className="shrink-0 text-primary" aria-hidden />
    case 'pending_approval':
      return <IconClock size={18} className="shrink-0 text-warning" aria-hidden />
    default:
      return <IconAlertTriangle size={18} className="shrink-0 text-destructive" aria-hidden />
  }
}

function buildSummaryText(results: BulkMeetingResult[], submitting: boolean): string {
  if (submitting) return 'Memproses pendaftaran per pertemuan secara berurutan…'
  const counts = { ticket: 0, pending_approval: 0, full: 0, failed: 0, timeout: 0 }
  for (const item of results) {
    counts[item.status] += 1
  }
  const parts = [`${counts.ticket} berhasil`]
  if (counts.pending_approval > 0) parts.push(`${counts.pending_approval} menunggu persetujuan`)
  if (counts.full > 0) parts.push(`${counts.full} penuh`)
  if (counts.failed > 0) parts.push(`${counts.failed} gagal pasti`)
  if (counts.timeout > 0) parts.push(`${counts.timeout} hasil tak diketahui`)
  return `Selesai: ${parts.join(', ')}. Simpan tiket yang berhasil sebelum menutup jendela ini.`
}

export function BulkRegisterResultStep({
  results,
  submitting,
  reconciledSlugs,
  onToggleReconciled,
  onRetryOne,
  onRetryFailed,
  onEditRow,
  onClose,
}: BulkRegisterResultStepProps) {
  const hasRetryable = results.some((item) => item.status === 'failed')
  const hasTimeout = results.some((item) => item.status === 'timeout')

  return (
    <div className="space-y-4">
      <div className="rounded-xl border border-border bg-muted/50 p-3 text-sm text-foreground">
        {buildSummaryText(results, submitting)}
      </div>

      {hasTimeout && (
        <p role="alert" className="rounded-lg bg-warning-soft p-3 text-xs text-warning">
          Ada permintaan dengan hasil tidak diketahui (timeout atau koneksi terputus). Periksa{' '}
          <Link to="/member" className="font-bold underline">
            Tiket saya
          </Link>{' '}
          atau email Anda, lalu centang konfirmasi pada baris terkait sebelum mencoba lagi agar
          tidak terjadi duplikasi.
        </p>
      )}

      <ul className="space-y-3">
        {results.map((item) => {
          const slug = item.meeting.slug
          const reconciled = Boolean(reconciledSlugs[slug])
          return (
            <li key={slug} className="space-y-3 rounded-xl border border-border bg-card p-4">
              <div className="flex flex-wrap items-start justify-between gap-2">
                <div className="flex min-w-0 items-start gap-2">
                  <ResultIcon status={item.status} />
                  <div className="min-w-0">
                    <p className="text-sm font-bold text-foreground wrap-anywhere">
                      P{item.meeting.position} · {item.meeting.title}
                    </p>
                    {item.message && (
                      <p className="mt-0.5 text-xs text-muted-foreground wrap-anywhere">
                        {item.message}
                      </p>
                    )}
                  </div>
                </div>
                {resultBadge(item.status)}
              </div>

              {item.status === 'full' && (
                <div className="flex flex-wrap gap-2">
                  <Button asChild variant="outline" size="sm">
                    <Link to="/e/$slug" params={{ slug }}>
                      Buka halaman acara untuk antre
                    </Link>
                  </Button>
                  {!submitting && (
                    <Button
                      type="button"
                      variant="outline"
                      size="sm"
                      onClick={() => onEditRow(slug)}
                    >
                      <IconEdit size={15} aria-hidden />
                      Koreksi & pilih ulang
                    </Button>
                  )}
                </div>
              )}

              {item.status === 'failed' && !submitting && (
                <div className="flex flex-wrap gap-2">
                  <Button type="button" variant="outline" size="sm" onClick={() => onEditRow(slug)}>
                    <IconEdit size={15} aria-hidden />
                    Koreksi data
                  </Button>
                  <Button
                    type="button"
                    variant="outline"
                    size="sm"
                    onClick={() => onRetryOne(slug)}
                  >
                    <IconRefresh size={15} aria-hidden />
                    Coba lagi
                  </Button>
                </div>
              )}

              {item.status === 'timeout' && !submitting && (
                <div className="space-y-2 rounded-lg border border-warning/30 bg-warning-soft p-3">
                  <div className="flex items-start gap-2">
                    <Checkbox
                      id={`reconcile-${slug}`}
                      checked={reconciled}
                      onCheckedChange={(checked) => onToggleReconciled(slug, Boolean(checked))}
                      className="mt-0.5"
                    />
                    <Label
                      htmlFor={`reconcile-${slug}`}
                      className="cursor-pointer text-xs leading-snug text-foreground"
                    >
                      Saya sudah memeriksa Tiket saya atau email dan tiket untuk pertemuan ini belum
                      terbit.
                    </Label>
                  </div>
                  <div className="flex flex-wrap gap-2">
                    <Button
                      type="button"
                      variant="outline"
                      size="sm"
                      disabled={!reconciled}
                      onClick={() => onRetryOne(slug)}
                    >
                      <IconRefresh size={15} aria-hidden />
                      Coba lagi (aman idempoten)
                    </Button>
                  </div>
                </div>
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
          )
        })}
      </ul>

      <div className="flex flex-wrap justify-end gap-2 pt-2">
        {hasRetryable && !submitting && (
          <Button type="button" variant="outline" onClick={onRetryFailed}>
            <IconRefresh size={16} aria-hidden />
            Ulangi yang gagal pasti
          </Button>
        )}
        <Button type="button" onClick={onClose} disabled={submitting}>
          Tutup
        </Button>
      </div>
    </div>
  )
}
