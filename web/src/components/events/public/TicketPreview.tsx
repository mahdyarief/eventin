import { useQuery } from '@tanstack/react-query'

import { axiosErrorMessage } from '@/lib/api/axios-error'
import { publicEventQueries, type PublicEvent } from '@/lib/api/queries/public-events'

import { TicketView } from './ticket-view'

export function RequestError({ error }: { error: unknown }) {
  if (!error) return null
  const status = (error as { response?: { status: number } }).response?.status
  const fallback =
    status && status < 500
      ? axiosErrorMessage(error)
      : 'Permintaan gagal. Periksa koneksi dan coba lagi.'
  const message = status === 429 ? 'Terlalu banyak permintaan. Coba lagi sebentar.' : fallback
  return (
    <p role="alert" className="rounded-lg bg-destructive-soft p-3 text-sm text-destructive">
      {message}
    </p>
  )
}

export function TicketPreview({
  event,
  token,
  code,
  primaryClassName,
  secondaryClassName,
  onRequest,
}: {
  event: PublicEvent
  token: string
  code: string
  primaryClassName: string
  secondaryClassName: string
  onRequest: () => void
}) {
  const preview = useQuery(publicEventQueries.preview(event.slug, token))
  if (preview.isPending) return <p role="status">Memuat tiket…</p>
  if (preview.data)
    return (
      <TicketView
        ticket={{
          event,
          code,
          token,
          name: preview.data.name,
          qr: preview.data.qr,
          ticket_holder_info: preview.data.ticket_holder_info,
          session_title: preview.data.session_title,
          area: preview.data.area,
          gate: preview.data.gate,
          rsvp_status: preview.data.rsvp_status,
          rsvp_updated_at: preview.data.rsvp_updated_at,
          checked_at: preview.data.checked_at,
        }}
      />
    )
  return (
    <>
      <RequestError error={preview.error} />
      <button className={primaryClassName} onClick={() => void preview.refetch()}>
        Coba lagi
      </button>
      <button className={secondaryClassName} onClick={onRequest}>
        Pulihkan tiket
      </button>
    </>
  )
}
