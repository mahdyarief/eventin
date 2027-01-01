import { IconCheck, IconTrash, IconX } from '@tabler/icons-react'
import { useMutation } from '@tanstack/react-query'
import { useState } from 'react'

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
        <button
          type="button"
          disabled={busy}
          onClick={() => submitRsvp('attending')}
          aria-pressed={status === 'attending'}
          className={`inline-flex cursor-pointer items-center justify-center gap-1.5 rounded-lg border px-3 py-2 text-sm font-bold transition disabled:opacity-60 ${
            status === 'attending'
              ? 'border-primary bg-primary text-primary-foreground'
              : 'border-input bg-card text-foreground hover:border-primary'
          }`}
        >
          <IconCheck size={16} aria-hidden />
          Hadir
        </button>
        <button
          type="button"
          disabled={busy}
          onClick={() => submitRsvp('not_attending')}
          aria-pressed={status === 'not_attending'}
          className={`inline-flex cursor-pointer items-center justify-center gap-1.5 rounded-lg border px-3 py-2 text-sm font-bold transition disabled:opacity-60 ${
            status === 'not_attending'
              ? 'border-destructive bg-destructive text-destructive-foreground'
              : 'border-input bg-card text-foreground hover:border-destructive'
          }`}
        >
          <IconX size={16} aria-hidden />
          Tidak hadir
        </button>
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
        <button
          type="button"
          disabled={busy}
          onClick={() => setConfirmOpen(true)}
          className="inline-flex w-full cursor-pointer items-center justify-center gap-1.5 rounded-lg border border-destructive/30 bg-card px-3 py-2 text-xs font-bold text-destructive hover:bg-destructive-soft disabled:opacity-60"
        >
          <IconTrash size={15} aria-hidden />
          Batalkan tiket ini
        </button>
      ) : (
        <div className="space-y-2.5 rounded-lg border border-destructive/30 bg-destructive-soft p-3 text-xs text-destructive">
          <p className="font-bold">Batalkan tiket ini?</p>
          <p>
            Hanya tiket peserta ini yang akan dibatalkan (bukan seluruh keluarga). QR ini akan
            berhenti berlaku dan 1 tempat akan dikembalikan ke kuota sesi &amp; area terkait.
          </p>
          <div className="grid grid-cols-2 gap-2">
            <button
              type="button"
              disabled={busy}
              onClick={submitCancel}
              className="cursor-pointer rounded-lg bg-destructive px-3 py-2 font-bold text-destructive-foreground hover:opacity-95 disabled:opacity-60"
            >
              {cancel.isPending ? 'Membatalkan…' : 'Ya, batalkan'}
            </button>
            <button
              type="button"
              disabled={busy}
              onClick={() => setConfirmOpen(false)}
              className="cursor-pointer rounded-lg border border-input bg-card px-3 py-2 font-bold text-foreground hover:bg-muted/50 disabled:opacity-60"
            >
              Kembali
            </button>
          </div>
        </div>
      )}
    </div>
  )
}
