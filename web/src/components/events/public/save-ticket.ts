import type { Ticket } from '@/lib/api/queries/public-events'
import { formatEventSchedule } from '@/lib/event-date'
import { formatPrice } from '@/lib/price'

// Keep the manual code and venue with the QR so the saved image works offline.
export function saveTicket(ticket: Ticket, image: HTMLImageElement, appName: string) {
  const canvas = document.createElement('canvas')
  canvas.width = 800
  const context = canvas.getContext('2d')
  if (!context) throw new Error('Canvas unavailable')
  const { event, name, code, session_title, area, gate } = ticket
  const areaLabels: Record<string, string> = {
    ikhwan: 'Area: Ikhwan',
    akhwat: 'Area: Akhwat',
  }
  const areaLabel = area ? (areaLabels[area] ?? '') : ''
  const resolvedGate = gate || event.gate
  const lines = [
    appName,
    event.title,
    formatEventSchedule(event),
    event.location,
    `HTM: ${formatPrice(event.price)}`,
    session_title ? `Sesi: ${session_title}` : '',
    areaLabel,
    resolvedGate ? `Gerbang: ${resolvedGate}` : '',
    name,
  ].filter((line): line is string => Boolean(line))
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
