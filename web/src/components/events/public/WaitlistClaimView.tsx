import { useMutation, useQuery } from '@tanstack/react-query'

import { axiosErrorMessage } from '@/lib/api/axios-error'
import { publicEventQueries, type PublicEvent } from '@/lib/api/queries/public-events'

import { TicketView } from './ticket-view'

interface WaitlistClaimViewProps {
  event: PublicEvent
  token: string
  primaryClassName: string
  secondaryClassName: string
  onBack: () => void
}

export function WaitlistClaimView({
  event,
  token,
  primaryClassName,
  secondaryClassName,
  onBack,
}: WaitlistClaimViewProps) {
  const preview = useQuery(publicEventQueries.previewWaitlistOffer(event.slug, token))
  const claim = useMutation(publicEventQueries.claimWaitlistOffer(event.slug))

  if (claim.data) {
    return <TicketView ticket={claim.data} />
  }

  if (preview.isPending) {
    return <p role="status">Memeriksa penawaran daftar tunggu…</p>
  }

  if (preview.error) {
    return (
      <>
        <h2 className="text-2xl font-extrabold tracking-tight text-destructive">
          Penawaran tidak tersedia
        </h2>
        <p role="alert" className="rounded-lg bg-destructive-soft p-3 text-sm text-destructive">
          {axiosErrorMessage(preview.error)}
        </p>
        <button type="button" className={secondaryClassName} onClick={onBack}>
          Kembali ke acara
        </button>
      </>
    )
  }

  const offer = preview.data
  const deadline = offer.offer_expires_at
    ? new Date(offer.offer_expires_at).toLocaleString('id-ID', {
        timeZone: event.timezone,
        dateStyle: 'long',
        timeStyle: 'short',
      })
    : null

  return (
    <div className="space-y-4">
      <h2 className="text-2xl font-extrabold tracking-tight">Klaim tiket daftar tunggu</h2>
      <p className="text-sm text-muted-foreground">
        Assalamu’alaikum <strong>{offer.name}</strong>. Satu tempat tersedia untuk Anda.
        {deadline && (
          <>
            {' '}
            Klaim sebelum <strong>{deadline}</strong> sebelum diteruskan ke antrean berikutnya.
          </>
        )}
      </p>
      <dl className="grid gap-2 rounded-xl bg-muted/50 p-4 text-sm text-foreground">
        <div>
          <dt className="text-xs text-muted-foreground">Email</dt>
          <dd className="font-semibold wrap-anywhere">{offer.email}</dd>
        </div>
        {offer.session_title && (
          <div>
            <dt className="text-xs text-muted-foreground">Sesi</dt>
            <dd className="font-semibold">{offer.session_title}</dd>
          </div>
        )}
        {offer.area && (
          <div>
            <dt className="text-xs text-muted-foreground">Area</dt>
            <dd className="font-semibold capitalize">{offer.area}</dd>
          </div>
        )}
      </dl>
      {claim.error && (
        <p role="alert" className="rounded-lg bg-destructive-soft p-3 text-sm text-destructive">
          {axiosErrorMessage(claim.error)}
        </p>
      )}
      <button
        type="button"
        className={primaryClassName}
        disabled={claim.isPending}
        onClick={() => claim.mutate(token)}
      >
        {claim.isPending ? 'Menerbitkan tiket…' : 'Konfirmasi & klaim tiket'}
      </button>
      <button type="button" className={secondaryClassName} onClick={onBack}>
        Batal
      </button>
    </div>
  )
}
