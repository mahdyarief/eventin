import { CheckCircle2, MailWarning, X } from 'lucide-react'

import { WhatsAppShareButton } from '@/components/events/WhatsAppShareButton'
import { Button } from '@/components/ui/button'
import type { ManagedEvent } from '@/lib/api/models/admin-event'
import type { IssuedTicket } from '@/lib/api/models/attendee'
import { buildTicketShareUrl } from '@/lib/whatsapp'
import { formatEventSchedule } from '@/lib/event-date'
import { formatPrice } from '@/lib/price'

interface IssuedTicketCardProps {
  ticket: IssuedTicket
  heading: string
  event?: ManagedEvent
  phone?: string
  whatsappTemplate?: string
  onClose: () => void
}

export function IssuedTicketCard({
  ticket,
  heading,
  event,
  phone,
  whatsappTemplate,
  onClose,
}: IssuedTicketCardProps) {
  const StatusIcon = ticket.email_sent ? CheckCircle2 : MailWarning
  const statusText = ticket.email_sent
    ? 'Email tiket telah dikirim ke peserta.'
    : 'Email belum terkirim (layanan email tidak aktif atau gagal). Simpan atau bagikan QR dan kode di bawah ini.'

  return (
    <section className="grid gap-3 rounded-xl border bg-muted/40 p-4">
      <div className="flex items-start justify-between gap-2">
        <div>
          <h3 className="font-semibold">{heading}</h3>
          <p className="text-sm text-muted-foreground">{ticket.name}</p>
        </div>
        <Button variant="ghost" size="icon" aria-label="Tutup info tiket" onClick={onClose}>
          <X />
        </Button>
      </div>
      <p className="flex items-start gap-2 text-sm text-muted-foreground">
        <StatusIcon className="mt-0.5 size-4 shrink-0" />
        <span>{statusText}</span>
      </p>
      <div className="flex flex-wrap items-center gap-4">
        <img
          src={ticket.qr}
          alt={`QR tiket ${ticket.name}`}
          className="size-32 rounded-lg border bg-white p-1"
        />
        <div className="grid gap-2 text-sm">
          <div className="grid gap-1">
            <span className="text-muted-foreground">Kode tiket manual</span>
            <code className="rounded bg-background px-2.5 py-1 font-mono text-base font-semibold tracking-wider">
              {ticket.code}
            </code>
          </div>
          {event && (
            <WhatsAppShareButton
              phone={phone}
              template={whatsappTemplate}
              data={{
                name: ticket.name,
                event: event.title,
                time: formatEventSchedule(event),
                location: event.location,
                price: formatPrice(event.price),
                gate: event.gate,
                code: ticket.code,
                ticket_url: buildTicketShareUrl(event.slug, undefined, ticket.code),
              }}
            />
          )}
        </div>
      </div>
    </section>
  )
}
