import { IconCheck, IconTrash, IconX } from '@tabler/icons-react'
import { useMutation } from '@tanstack/react-query'
import { useState } from 'react'

import { Button } from '@/components/ui/button'
import { axiosErrorMessage } from '@/lib/api/axios-error'
import { publicEventQueries, type RSVPStatus } from '@/lib/api/queries/public-events'

interface TicketRSVPActionsProps {
  slug: string
  token: string
  initialStatus?: RSVPStatus
  checkedAt?: string | null
  onCancelled: () => void
}

const rsvpLabel: Record<RSVPStatus, string> = {
  pending: 'Belum konfirmasi',
  attending: 'Konfirmasi: Hadir',
  not_attending: 'Konfirmasi: Tidak hadir',
}

export function TicketRSVPActions({
  slug,
  token,
  initialStatus = 'pending',
  checkedAt,
  onCancelled,
}: TicketRSVPActionsProps) {
  const [status, setStatus] = useState<RSVPStatus>(initialStatus)
  const [confirmOpen, setConfirmOpen] = useState(false)
  const [feedback, setFeedback] = useState('')
  const rsvp = useMutation(publicEventQueries.updateRsvp(slug))
  const cancel = useMutation(publicEventQueries.cancelTicket(slug))
  const busy = rsvp.isPending || cancel.isPending

  function submitRsvp(next: Exclude<RSVPStatus, 'pending'>) {
    setFeedback('')
    rsvp.mutate(
      { token, rsvp_status: next },
      {
        onSuccess: (data) => {
          setStatus(data.rsvp_status)
          setFeedback(
            next === 'attending'
              ? 'Terima kasih, kehadiran Anda telah dikonfirmasi.'
              : 'Status Anda dicatat sebagai tidak hadir.',
          )
        },
      },
    )
  }

  function submitCancel() {
    setFeedback('')
    cancel.mutate(token, {
      onSuccess: () => onCancelled(),
    })
  }

  if (checkedAt) {
    return (
      <div className="rounded-xl border border-border bg-muted/50 p-3 text-left text-xs text-foreground">
        <p className="font-bold">Tiket sudah check-in</p>
        <p className="mt-0.5 text-muted-foreground">
          Tiket yang sudah digunakan tidak dapat dibatalkan mandiri atau diubah RSVP-nya.
        </p>
      </div>
    )
  }

  const error = rsvp.error ?? cancel.error

  return (
    <div className="space-y-3 rounded-xl border border-border bg-muted/50 p-4 text-left">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <span className="text-xs font-bold tracking-wide text-muted-foreground uppercase">
          Konfirmasi Kehadiran (RSVP)
        </span>
        <span className="rounded-full bg-card px-2.5 py-0.5 text-xs font-semibold text-foreground ring-1 ring-border">
          {rsvpLabel[status]}
        </span>
      </div>

      <div className="grid grid-cols-2 gap-2">
        <Button
          type="button"
          disabled={busy}
          onClick={() => submitRsvp('attending')}
          aria-pressed={status === 'attending'}
          variant={status === 'attending' ? 'primary' : 'outline'}
          className="h-11 rounded-lg font-bold"
        >
          <IconCheck size={16} aria-hidden />
          Hadir
        </Button>
        <Button
          type="button"
          disabled={busy}
          onClick={() => submitRsvp('not_attending')}
          aria-pressed={status === 'not_attending'}
          variant={status === 'not_attending' ? 'destructive' : 'outline'}
          className="h-11 rounded-lg font-bold"
        >
          <IconX size={16} aria-hidden />
          Tidak hadir
        </Button>
      </div>

      {feedback && (
        <p role="status" className="text-xs font-medium text-primary">
          {feedback}
        </p>
      )}
      {error && (
        <p role="alert" className="rounded-lg bg-destructive-soft p-2.5 text-xs text-destructive">
          {axiosErrorMessage(error)}
        </p>
      )}

      {!confirmOpen ? (
        <Button
          type="button"
          disabled={busy}
          onClick={() => setConfirmOpen(true)}
          variant="outline"
          className="h-11 w-full rounded-lg font-bold text-destructive"
        >
          <IconTrash size={15} aria-hidden />
          Batalkan tiket ini
        </Button>
      ) : (
        <div className="space-y-2.5 rounded-lg border border-destructive/30 bg-destructive-soft p-3 text-xs text-destructive">
          <p className="font-bold">Batalkan tiket ini?</p>
          <p>
            Hanya tiket peserta ini yang akan dibatalkan (bukan seluruh keluarga). QR ini akan
            berhenti berlaku dan 1 tempat akan dikembalikan ke kuota sesi &amp; area terkait.
          </p>
          <div className="grid grid-cols-2 gap-2">
            <Button
              type="button"
              disabled={busy}
              onClick={submitCancel}
              variant="destructive"
              className="h-11 rounded-lg font-bold"
            >
              {cancel.isPending ? 'Membatalkan…' : 'Ya, batalkan'}
            </Button>
            <Button
              type="button"
              disabled={busy}
              onClick={() => setConfirmOpen(false)}
              variant="outline"
              className="h-11 rounded-lg font-bold"
            >
              Kembali
            </Button>
          </div>
        </div>
      )}
    </div>
  )
}
