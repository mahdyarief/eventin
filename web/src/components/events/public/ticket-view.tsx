import { IconCircleCheck, IconDownload } from '@tabler/icons-react'
import { useRef, useState } from 'react'
import type { Ticket } from '@/lib/api/queries/public-events'
import { useOrganizer } from '@/lib/api/queries/organizer'
import { resolveThemeColor } from '@/lib/event-customization'
import { schedule } from './event-time'
import { TicketHolderInfoBox } from './TicketHolderInfoBox'

// Keep the manual code and venue with the QR so the saved image works offline.
function saveTicket(ticket: Ticket, image: HTMLImageElement, appName: string) {
  const canvas = document.createElement('canvas')
  canvas.width = 800
  const context = canvas.getContext('2d')
  if (!context) throw new Error('Canvas unavailable')
  const { event, name, code } = ticket
  const lines = [appName, event.title, schedule(event), event.location, event.gate, name].filter(
    (line): line is string => Boolean(line),
  )
  const wrapped = lines.flatMap((line) => {
    context.font = 'bold 32px sans-serif'
    const rows: string[] = []
    let row = ''
    for (const word of line.split(/\s+/)) {
      if (row && context.measureText(row + ' ' + word).width > 720) {
        rows.push(row)
        row = ''
      }
      row = row ? row + ' ' + word : word
    }
    rows.push(row)
    return rows
  })
  canvas.height = wrapped.length * 52 + 680
  context.fillStyle = '#fff'
  context.fillRect(0, 0, canvas.width, canvas.height)
  context.fillStyle = '#103e34'
  context.textAlign = 'center'
  wrapped.forEach((line, i) => {
    context.font = i === 1 ? 'bold 32px sans-serif' : '28px sans-serif'
    context.fillText(line, 400, 66 + i * 52, 720)
  })
  context.imageSmoothingEnabled = false
  context.drawImage(image, 144, wrapped.length * 52 + 42, 512, 512)
  context.font = 'bold 38px monospace'
  context.fillText(code, 400, canvas.height - 64, 720)
  const link = document.createElement('a')
  link.download = 'tiket-' + event.slug + '.png'
  link.href = canvas.toDataURL('image/png')
  link.click()
}

export function TicketView({ ticket }: { ticket: Ticket }) {
  const image = useRef<HTMLImageElement>(null)
  const [ready, setReady] = useState(false)
  const [error, setError] = useState(false)
  const profile = useOrganizer()
  const accentColor = resolveThemeColor(ticket.event.theme_color)
  const holderInfo = ticket.ticket_holder_info ?? ticket.event.ticket_holder_info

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
      <TicketHolderInfoBox info={holderInfo} />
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
