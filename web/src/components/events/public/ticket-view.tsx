import { IconCircleCheck, IconCircleX, IconDownload, IconFileTypePdf } from '@tabler/icons-react'
import { useMutation } from '@tanstack/react-query'
import { useRef, useState } from 'react'
import { downloadBlob } from '@/components/events/admin/download-blob'
import { WhatsAppShareButton } from '@/components/events/WhatsAppShareButton'
import { publicEventQueries, type Ticket } from '@/lib/api/queries/public-events'
import { useOrganizer } from '@/lib/api/queries/organizer'
import { resolveThemeColor } from '@/lib/event-customization'
import { buildTicketShareUrl } from '@/lib/whatsapp'
import { formatEventSchedule } from '@/lib/event-date'
import { saveTicket } from './save-ticket'
import { TicketHolderInfoBox } from './TicketHolderInfoBox'
import { TicketMaterialsSection } from './TicketMaterialsSection'
import { TicketMetaDetails } from './TicketMetaDetails'
import { TicketRSVPActions } from './TicketRSVPActions'

export function TicketView({ ticket }: { ticket: Ticket }) {
  const image = useRef<HTMLImageElement>(null)
  const [ready, setReady] = useState(false)
  const [error, setError] = useState(false)
  const [cancelled, setCancelled] = useState(Boolean(ticket.cancelled_at))
  const [pdfError, setPdfError] = useState(false)
  const downloadPdf = useMutation(publicEventQueries.downloadPdf(ticket.event.slug))
  const profile = useOrganizer()
  const accentColor = resolveThemeColor(ticket.event.theme_color)
  const holderInfo = ticket.ticket_holder_info ?? ticket.event.ticket_holder_info

  if (cancelled) {
    return (
      <div className="space-y-3 text-center">
        <IconCircleX size={40} className="mx-auto text-destructive" aria-hidden />
        <h2 className="text-2xl font-extrabold text-destructive" role="status">
          Tiket dibatalkan
        </h2>
        {ticket.name && <p className="font-semibold wrap-anywhere">{ticket.name}</p>}
        <p className="text-sm text-muted-foreground">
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
  function handleDownloadPdf() {
    if (!ticket.token) return
    setPdfError(false)
    downloadPdf.mutate(
      { token: ticket.token, code: ticket.code },
      {
        onSuccess: (blob) => downloadBlob(blob, `tiket-${ticket.event.slug}.pdf`),
        onError: () => setPdfError(true),
      },
    )
  }
  return (
    <div className="space-y-4 text-center">
      <IconCircleCheck size={40} className="mx-auto text-primary" aria-hidden />
      <h2 className="text-2xl font-extrabold" role="status">
        Tiket Anda
      </h2>
      {ticket.name && <p className="font-semibold wrap-anywhere">{ticket.name}</p>}
      <p className="text-sm text-muted-foreground">Tunjukkan QR ini kepada petugas saat masuk.</p>
      <img
        ref={image}
        src={ticket.qr}
        alt="QR tiket masuk"
        onLoad={() => setReady(true)}
        onError={() => setError(true)}
        className="mx-auto aspect-square w-full max-w-64"
      />
      {ticket.code && (
        <p className="text-sm text-muted-foreground">
          Kode masuk
          <span className="mt-1 block font-mono text-xl font-bold tracking-wider wrap-anywhere text-foreground">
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
        <TicketMaterialsSection
          slug={ticket.event.slug}
          token={ticket.token}
          checkedAt={ticket.checked_at}
        />
      )}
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
      {ticket.token && (
        <button
          type="button"
          onClick={handleDownloadPdf}
          disabled={downloadPdf.isPending}
          className="inline-flex w-full cursor-pointer items-center justify-center gap-2 rounded-xl border border-border bg-card px-4 py-3 font-bold text-foreground hover:bg-muted/50 disabled:opacity-60"
        >
          <IconFileTypePdf size={19} aria-hidden />
          {downloadPdf.isPending ? 'Menyiapkan PDF…' : 'Unduh PDF tiket'}
        </button>
      )}
      <WhatsAppShareButton
        template={ticket.event.whatsapp_template}
        variant="outline"
        size="lg"
        className="w-full rounded-xl font-bold"
        data={{
          name: ticket.name,
          event: ticket.event.title,
          time: formatEventSchedule(ticket.event),
          location: ticket.event.location,
          session: ticket.session_title,
          gate: ticket.gate || ticket.event.gate,
          code: ticket.code,
          ticket_url: buildTicketShareUrl(ticket.event.slug, ticket.token, ticket.code),
        }}
      />
      {error && (
        <p role="alert" className="text-sm text-destructive">
          Tiket gagal diunduh. Simpan tangkapan layar kode masuk.
        </p>
      )}
      {pdfError && (
        <p role="alert" className="text-sm text-destructive">
          PDF tiket gagal dibuat. Coba lagi atau gunakan tombol Simpan tiket.
        </p>
      )}
      {ticket.email_sent !== undefined && (
        <p className="text-sm text-muted-foreground">
          {ticket.email_sent
            ? 'Salinan tiket masuk antrean email. Simpan tiket PNG sebelum menutup halaman ini.'
            : 'Email gagal masuk antrean. Simpan tiket PNG sebelum menutup halaman ini.'}
        </p>
      )}
    </div>
  )
}
