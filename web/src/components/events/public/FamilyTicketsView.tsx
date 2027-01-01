import { CircleCheck, Download, FileText, MessageCircle, MoreHorizontal } from 'lucide-react'
import { useMutation } from '@tanstack/react-query'
import { useRef, useState } from 'react'

import { downloadBlob } from '@/components/events/admin/download-blob'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { useOrganizer } from '@/lib/api/queries/organizer'
import {
  publicEventQueries,
  type FamilyTicketBatch,
  type Ticket,
} from '@/lib/api/queries/public-events'
import { resolveThemeColor } from '@/lib/event-customization'
import { formatEventSchedule } from '@/lib/event-date'
import { formatPrice } from '@/lib/price'
import {
  buildTicketShareUrl,
  buildWhatsAppShareUrl,
  DEFAULT_WHATSAPP_TEMPLATE,
  renderWhatsAppTemplate,
} from '@/lib/whatsapp'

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

  const waMessage = renderWhatsAppTemplate(
    ticket.event.whatsapp_template?.trim() || DEFAULT_WHATSAPP_TEMPLATE,
    {
      name: ticket.name,
      event: ticket.event.title,
      time: formatEventSchedule(ticket.event),
      location: ticket.event.location,
      price: formatPrice(ticket.event.price),
      session: ticket.session_title,
      gate: ticket.gate || ticket.event.gate,
      code: ticket.code,
      ticket_url: buildTicketShareUrl(ticket.event.slug, ticket.token, ticket.code),
    },
  )
  const waHref = buildWhatsAppShareUrl(undefined, waMessage)

  return (
    <div className="space-y-3 rounded-2xl border border-border bg-muted/50 p-4 text-center">
      <p className="text-xs font-bold tracking-wide text-muted-foreground uppercase">
        Tiket #{index + 1}
      </p>
      {ticket.name && (
        <p className="text-base font-bold wrap-anywhere text-foreground">{ticket.name}</p>
      )}
      <TicketMetaDetails area={ticket.area} gate={ticket.gate || ticket.event.gate} />
      <img
        ref={image}
        src={ticket.qr}
        alt={`QR tiket ${ticket.name ?? index + 1}`}
        onLoad={() => setReady(true)}
        onError={() => setError(true)}
        className="mx-auto aspect-square w-full max-w-52 rounded-lg bg-white p-1"
      />
      {ticket.code && (
        <p className="text-xs text-muted-foreground">
          Kode masuk
          <span className="mt-0.5 block font-mono text-lg font-bold tracking-wider wrap-anywhere text-foreground">
            {ticket.code}
          </span>
        </p>
      )}
      <div className="flex items-center gap-2">
        <Button
          type="button"
          onClick={download}
          disabled={!ready}
          style={{ backgroundColor: accentColor }}
          className="h-10 flex-1 rounded-xl font-bold text-white hover:opacity-95"
        >
          <Download size={17} aria-hidden />
          Simpan tiket
        </Button>
        <DropdownMenu>
          <DropdownMenuTrigger asChild>
            <Button
              type="button"
              variant="outline"
              size="icon"
              aria-label={`Aksi lain untuk tiket ${ticket.name ?? index + 1}`}
              className="size-10 shrink-0 rounded-xl border-border bg-card text-foreground hover:bg-muted/50"
            >
              <MoreHorizontal />
            </Button>
          </DropdownMenuTrigger>
          <DropdownMenuContent align="end" className="w-48">
            <DropdownMenuGroup>
              {ticket.token && (
                <DropdownMenuItem onSelect={handleDownloadPdf} disabled={downloadPdf.isPending}>
                  <FileText size={16} aria-hidden />
                  {downloadPdf.isPending ? 'Menyiapkan PDF…' : 'Unduh PDF'}
                </DropdownMenuItem>
              )}
              <DropdownMenuItem asChild>
                <a href={waHref} target="_blank" rel="noopener noreferrer">
                  <MessageCircle />
                  Bagikan ke WhatsApp
                </a>
              </DropdownMenuItem>
            </DropdownMenuGroup>
          </DropdownMenuContent>
        </DropdownMenu>
      </div>
      {ticket.token && (
        <a
          href={`#ticket=${encodeURIComponent(ticket.token)}&code=${encodeURIComponent(ticket.code)}`}
          className="block py-1 text-center text-xs font-bold text-primary underline-offset-4 hover:underline"
        >
          Kelola RSVP / Batalkan tiket ini
        </a>
      )}
      {error && (
        <p role="alert" className="text-xs text-destructive">
          Tiket gagal diunduh. Simpan tangkapan layar kode masuk.
        </p>
      )}
      {pdfError && (
        <p role="alert" className="text-xs text-destructive">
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
        <CircleCheck size={40} className="mx-auto text-primary" aria-hidden />
        <h2 className="text-2xl font-extrabold" role="status">
          {batch.tickets.length} tiket keluarga diterbitkan
        </h2>
        <p className="text-sm text-muted-foreground">
          Setiap anggota memiliki QR dan kode masuk tersendiri untuk dipindai di gerbang.
        </p>
      </div>

      <TicketMetaDetails sessionTitle={batch.tickets[0]?.session_title} />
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

      <p className="text-center text-sm text-muted-foreground">
        {batch.email_sent
          ? `Salinan seluruh tiket dikirim ke ${batch.email}.`
          : 'Pengiriman email gagal. Simpan setiap tiket sebelum menutup halaman ini.'}
      </p>
    </div>
  )
}
