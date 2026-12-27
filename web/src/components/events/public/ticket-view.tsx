import { IconCircleCheck, IconCircleX, IconDownload } from '@tabler/icons-react'
import { useRef, useState } from 'react'
import { WhatsAppShareButton } from '@/components/events/WhatsAppShareButton'
import type { Ticket } from '@/lib/api/queries/public-events'
import { useOrganizer } from '@/lib/api/queries/organizer'
import { resolveThemeColor } from '@/lib/event-customization'
import { buildEventTimeLabel, buildTicketShareUrl } from '@/lib/whatsapp'
import { saveTicket } from './save-ticket'
import { TicketHolderInfoBox } from './TicketHolderInfoBox'
import { TicketMetaDetails } from './TicketMetaDetails'
import { TicketRSVPActions } from './TicketRSVPActions'

export function TicketView({ ticket }: { ticket: Ticket }) {
  const image = useRef<HTMLImageElement>(null)
  const [ready, setReady] = useState(false)
  const [error, setError] = useState(false)
  const [cancelled, setCancelled] = useState(Boolean(ticket.cancelled_at))
  const profile = useOrganizer()
  const accentColor = resolveThemeColor(ticket.event.theme_color)
  const holderInfo = ticket.ticket_holder_info ?? ticket.event.ticket_holder_info

  if (cancelled) {
    return (
      <div className="space-y-3 text-center">
        <IconCircleX size={40} className="mx-auto text-[#982e10]" aria-hidden />
        <h2 className="text-2xl font-extrabold text-[#982e10]" role="status">
          Tiket dibatalkan
        </h2>
        {ticket.name && <p className="font-semibold wrap-anywhere">{ticket.name}</p>}
        <p className="text-sm text-[#526c66]">
          Tiket ini sudah tidak berlaku dan 1 tempat telah dikembalikan ke kuota sesi &amp; area
          terkait.
        </p>
      </div>
    )
  }

  function download() {
    if (!image.current) return
    try {
      saveTicket(ticket, image.current, profile.app_name)
    } catch {
      setError(true)
    }
  }
  return (
    <div className="space-y-4 text-center">
      <IconCircleCheck size={40} className="mx-auto text-[#08705c]" aria-hidden />
      <h2 className="text-2xl font-extrabold" role="status">
        Tiket Anda
      </h2>
      {ticket.name && <p className="font-semibold wrap-anywhere">{ticket.name}</p>}
      <p className="text-sm text-[#526c66]">Tunjukkan QR ini kepada petugas saat masuk.</p>
      <img
        ref={image}
        src={ticket.qr}
        alt="QR tiket masuk"
        onLoad={() => setReady(true)}
        onError={() => setError(true)}
        className="mx-auto aspect-square w-full max-w-64"
      />
      {ticket.code && (
        <p className="text-sm text-[#526c66]">
          Kode masuk
          <span className="mt-1 block font-mono text-xl font-bold tracking-wider wrap-anywhere text-[#163a35]">
            {ticket.code}
          </span>
        </p>
      )}
      <TicketMetaDetails
        sessionTitle={ticket.session_title}
        area={ticket.area}
        gate={ticket.gate || ticket.event.gate}
      />
      <TicketHolderInfoBox info={holderInfo} />
      {ticket.token && ticket.event.status !== 'cancelled' && (
        <TicketRSVPActions
          slug={ticket.event.slug}
          token={ticket.token}
          initialStatus={ticket.rsvp_status}
          checkedAt={ticket.checked_at}
          onCancelled={() => setCancelled(true)}
        />
      )}
      <button
        type="button"
        onClick={download}
        disabled={!ready}
        style={{ backgroundColor: accentColor }}
        className="inline-flex w-full cursor-pointer items-center justify-center gap-2 rounded-xl px-4 py-3 font-bold text-white hover:opacity-95 disabled:opacity-60"
      >
        <IconDownload size={19} aria-hidden />
        Simpan tiket
      </button>
      <WhatsAppShareButton
        template={ticket.event.whatsapp_template}
        variant="outline"
        size="lg"
        className="w-full rounded-xl font-bold"
        data={{
          name: ticket.name,
          event: ticket.event.title,
          time: buildEventTimeLabel(ticket.event.starts_at, ticket.event.timezone),
          location: ticket.event.location,
          session: ticket.session_title,
          gate: ticket.gate || ticket.event.gate,
          code: ticket.code,
          ticket_url: buildTicketShareUrl(ticket.event.slug, ticket.token, ticket.code),
        }}
      />
      {error && (
        <p role="alert" className="text-sm text-[#982e10]">
          Tiket gagal diunduh. Simpan tangkapan layar kode masuk.
        </p>
      )}
      {ticket.email_sent !== undefined && (
        <p className="text-sm text-[#526c66]">
          {ticket.email_sent
            ? 'Salinan tiket dikirim ke email Anda.'
            : 'Pengiriman email gagal. Simpan tiket sebelum menutup halaman ini.'}
        </p>
      )}
    </div>
  )
}
