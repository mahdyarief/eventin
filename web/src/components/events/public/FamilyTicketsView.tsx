import { IconCircleCheck, IconDownload, IconFileTypePdf } from '@tabler/icons-react'
import { useMutation } from '@tanstack/react-query'
import { useRef, useState } from 'react'

import { downloadBlob } from '@/components/events/admin/download-blob'
import { WhatsAppShareButton } from '@/components/events/WhatsAppShareButton'
import { useOrganizer } from '@/lib/api/queries/organizer'
import {
  publicEventQueries,
  type FamilyTicketBatch,
  type Ticket,
} from '@/lib/api/queries/public-events'
import { resolveThemeColor } from '@/lib/event-customization'
import { buildEventTimeLabel, buildTicketShareUrl } from '@/lib/whatsapp'

import { saveTicket } from './save-ticket'
import { TicketHolderInfoBox } from './TicketHolderInfoBox'
import { TicketMetaDetails } from './TicketMetaDetails'

function FamilyTicketCard({
  ticket,
  index,
  accentColor,
  appName,
}: {
  ticket: Ticket
  index: number
  accentColor: string
  appName: string
}) {
  const image = useRef<HTMLImageElement>(null)
  const [ready, setReady] = useState(false)
  const [error, setError] = useState(false)
  const [pdfError, setPdfError] = useState(false)
  const downloadPdf = useMutation(publicEventQueries.downloadPdf(ticket.event.slug))

  function download() {
    if (!image.current) return
    try {
      saveTicket(ticket, image.current, appName)
    } catch {
      setError(true)
    }
  }

  function handleDownloadPdf() {
    if (!ticket.token) return
    setPdfError(false)
    downloadPdf.mutate(
      { token: ticket.token, code: ticket.code },
      {
        onSuccess: (blob) => downloadBlob(blob, `tiket-${ticket.event.slug}-${index + 1}.pdf`),
        onError: () => setPdfError(true),
      },
    )
  }

  return (
    <div className="space-y-3 rounded-2xl border border-[#dbe5df] bg-[#f9fbfa] p-4 text-center">
      <p className="text-xs font-bold tracking-wide text-[#526c66] uppercase">Tiket #{index + 1}</p>
      {ticket.name && (
        <p className="text-base font-bold wrap-anywhere text-[#163a35]">{ticket.name}</p>
      )}
      <img
        ref={image}
        src={ticket.qr}
        alt={`QR tiket ${ticket.name ?? index + 1}`}
        onLoad={() => setReady(true)}
        onError={() => setError(true)}
        className="mx-auto aspect-square w-full max-w-52 rounded-lg bg-white p-1"
      />
      {ticket.code && (
        <p className="text-xs text-[#526c66]">
          Kode masuk
          <span className="mt-0.5 block font-mono text-lg font-bold tracking-wider wrap-anywhere text-[#163a35]">
            {ticket.code}
          </span>
        </p>
      )}
      <button
        type="button"
        onClick={download}
        disabled={!ready}
        style={{ backgroundColor: accentColor }}
        className="inline-flex w-full cursor-pointer items-center justify-center gap-2 rounded-xl px-3 py-2.5 text-sm font-bold text-white hover:opacity-95 disabled:opacity-60"
      >
        <IconDownload size={17} aria-hidden />
        Simpan tiket
      </button>
      {ticket.token && (
        <button
          type="button"
          onClick={handleDownloadPdf}
          disabled={downloadPdf.isPending}
          className="inline-flex w-full cursor-pointer items-center justify-center gap-2 rounded-xl border border-[#c6d6cf] bg-white px-3 py-2.5 text-sm font-bold text-[#163a35] hover:bg-[#f2f6f4] disabled:opacity-60"
        >
          <IconFileTypePdf size={17} aria-hidden />
          {downloadPdf.isPending ? 'Menyiapkan PDF…' : 'Unduh PDF'}
        </button>
      )}
      <WhatsAppShareButton
        template={ticket.event.whatsapp_template}
        variant="outline"
        size="sm"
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
      {ticket.token && (
        <a
          href={`#ticket=${encodeURIComponent(ticket.token)}&code=${encodeURIComponent(ticket.code)}`}
          className="block py-1 text-center text-xs font-bold text-[#086451] underline-offset-4 hover:underline"
        >
          Kelola RSVP / Batalkan tiket ini
        </a>
      )}
      {error && (
        <p role="alert" className="text-xs text-[#982e10]">
          Tiket gagal diunduh. Simpan tangkapan layar kode masuk.
        </p>
      )}
      {pdfError && (
        <p role="alert" className="text-xs text-[#982e10]">
          PDF tiket gagal dibuat. Coba lagi atau gunakan Simpan tiket.
        </p>
      )}
    </div>
  )
}

export function FamilyTicketsView({ batch }: { batch: FamilyTicketBatch }) {
  const profile = useOrganizer()
  const accentColor = resolveThemeColor(batch.event.theme_color)
  const holderInfo = batch.event.ticket_holder_info

  return (
    <div className="space-y-4">
      <div className="space-y-2 text-center">
        <IconCircleCheck size={40} className="mx-auto text-[#08705c]" aria-hidden />
        <h2 className="text-2xl font-extrabold" role="status">
          {batch.tickets.length} tiket keluarga diterbitkan
        </h2>
        <p className="text-sm text-[#526c66]">
          Setiap anggota memiliki QR dan kode masuk tersendiri untuk dipindai di gerbang.
        </p>
      </div>

      <TicketMetaDetails
        sessionTitle={batch.tickets[0]?.session_title}
        area={batch.tickets[0]?.area}
        gate={batch.tickets[0]?.gate || batch.event.gate}
      />
      <div className="grid gap-3">
        {batch.tickets.map((ticket, index) => (
          <FamilyTicketCard
            key={ticket.code || index}
            ticket={ticket}
            index={index}
            accentColor={accentColor}
            appName={profile.app_name}
          />
        ))}
      </div>

      <TicketHolderInfoBox info={holderInfo} />

      <p className="text-center text-sm text-[#526c66]">
        {batch.email_sent
          ? `Salinan seluruh tiket dikirim ke ${batch.email}.`
          : 'Pengiriman email gagal. Simpan setiap tiket sebelum menutup halaman ini.'}
      </p>
    </div>
  )
}
