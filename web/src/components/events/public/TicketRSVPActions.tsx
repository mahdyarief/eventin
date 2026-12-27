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
      <div className="rounded-xl border border-[#dbe5df] bg-[#f6faf8] p-3 text-left text-xs text-[#215247]">
        <p className="font-bold">Tiket sudah check-in</p>
        <p className="mt-0.5 text-[#526c66]">
          Tiket yang sudah digunakan tidak dapat dibatalkan mandiri atau diubah RSVP-nya.
        </p>
      </div>
    )
  }

  const error = rsvp.error ?? cancel.error

  return (
    <div className="space-y-3 rounded-xl border border-[#dbe5df] bg-[#f6faf8] p-4 text-left">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <span className="text-xs font-bold tracking-wide text-[#526c66] uppercase">
          Konfirmasi Kehadiran (RSVP)
        </span>
        <span className="rounded-full bg-white px-2.5 py-0.5 text-xs font-semibold text-[#163a35] ring-1 ring-[#dbe5df]">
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
              ? 'border-[#086451] bg-[#086451] text-white'
              : 'border-[#c8d6d1] bg-white text-[#163a35] hover:border-[#086451]'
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
              ? 'border-[#982e10] bg-[#982e10] text-white'
              : 'border-[#c8d6d1] bg-white text-[#163a35] hover:border-[#982e10]'
          }`}
        >
          <IconX size={16} aria-hidden />
          Tidak hadir
        </button>
      </div>

      {feedback && (
        <p role="status" className="text-xs font-medium text-[#086451]">
          {feedback}
        </p>
      )}
      {error && (
        <p role="alert" className="rounded-lg bg-[#fff0ea] p-2.5 text-xs text-[#982e10]">
          {axiosErrorMessage(error)}
        </p>
      )}

      {!confirmOpen ? (
        <button
          type="button"
          disabled={busy}
          onClick={() => setConfirmOpen(true)}
          className="inline-flex w-full cursor-pointer items-center justify-center gap-1.5 rounded-lg border border-[#e5c7bf] bg-white px-3 py-2 text-xs font-bold text-[#982e10] hover:bg-[#fff0ea] disabled:opacity-60"
        >
          <IconTrash size={15} aria-hidden />
          Batalkan tiket ini
        </button>
      ) : (
        <div className="space-y-2.5 rounded-lg border border-[#e5c7bf] bg-[#fff5f2] p-3 text-xs text-[#6d2410]">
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
              className="cursor-pointer rounded-lg bg-[#982e10] px-3 py-2 font-bold text-white hover:opacity-95 disabled:opacity-60"
            >
              {cancel.isPending ? 'Membatalkan…' : 'Ya, batalkan'}
            </button>
            <button
              type="button"
              disabled={busy}
              onClick={() => setConfirmOpen(false)}
              className="cursor-pointer rounded-lg border border-[#c8d6d1] bg-white px-3 py-2 font-bold text-[#163a35] hover:bg-[#f6faf8] disabled:opacity-60"
            >
              Kembali
            </button>
          </div>
        </div>
      )}
    </div>
  )
}
