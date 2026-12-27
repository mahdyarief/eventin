import type { WhatsAppPlaceholder } from '@/lib/api/models/whatsapp'

export const DEFAULT_WHATSAPP_TEMPLATE = `Assalamu'alaikum {{name}},

Berikut informasi tiket Anda untuk acara *{{event}}*:
- Waktu: {{time}}
- Lokasi: {{location}}
- Sesi: {{session}}
- Gerbang: {{gate}}
- Kode Tiket: {{code}}

Lihat tiket QR Anda di sini:
{{ticket_url}}

Jazakallahu khairan.`

export const WHATSAPP_PLACEHOLDERS: WhatsAppPlaceholder[] = [
  { key: 'name', label: 'Nama', description: 'Nama peserta', example: 'Ahmad Fauzi' },
  { key: 'event', label: 'Acara', description: 'Judul acara', example: 'Kajian Fiqih Muamalah' },
  {
    key: 'time',
    label: 'Waktu',
    description: 'Tanggal & jam acara',
    example: 'Sabtu, 27 Des 2026 pukul 09.00 WIB',
  },
  {
    key: 'location',
    label: 'Lokasi',
    description: 'Tempat pelaksanaan',
    example: 'Masjid Al-Ikhlas, Aula Utama',
  },
  { key: 'session', label: 'Sesi', description: 'Nama sesi (bila ada)', example: 'Sesi Pagi' },
  {
    key: 'gate',
    label: 'Gerbang',
    description: 'Gerbang masuk (bila ada)',
    example: 'Gerbang A (Ikhwan)',
  },
  {
    key: 'code',
    label: 'Kode Tiket',
    description: 'Kode tiket manual',
    example: 'EVTN-4K9M-2P7Q',
  },
  {
    key: 'ticket_url',
    label: 'URL Tiket',
    description: 'Tautan tiket / halaman acara',
    example: 'https://eventin.id/e/kajian-fiqih#ticket=abc',
  },
]

export interface WhatsAppTemplateData {
  name?: string
  event?: string
  time?: string
  location?: string
  session?: string
  gate?: string
  code?: string
  ticket_url?: string
}

/**
 * Normalizes Indonesian phone numbers (e.g. 0812...) to international
 * WhatsApp format (62812...). Returns '' if no digits are present.
 */
export function normalizeWhatsAppPhone(raw?: string | null): string {
  if (!raw) return ''
  const digits = raw.replace(/\D/g, '')
  if (!digits) return ''
  if (digits.startsWith('0062')) return `62${digits.slice(4)}`
  if (digits.startsWith('620')) return `62${digits.slice(3)}`
  if (digits.startsWith('0')) return `62${digits.slice(1)}`
  if (digits.startsWith('8') && digits.length >= 9) return `62${digits}`
  return digits
}

/**
 * Single-pass placeholder substitution so values containing {{...}}
 * are never re-expanded.
 */
export function renderWhatsAppTemplate(template: string, data: WhatsAppTemplateData): string {
  const values: Record<string, string> = {
    name: (data.name ?? '').trim(),
    event: (data.event ?? '').trim(),
    time: (data.time ?? '').trim(),
    location: (data.location ?? '').trim(),
    session: (data.session ?? '').trim(),
    gate: (data.gate ?? '').trim(),
    code: (data.code ?? '').trim(),
    ticket_url: (data.ticket_url ?? '').trim(),
  }
  const rendered = template.replace(/\{\{\s*([a-zA-Z0-9_]+)\s*\}\}/g, (_, key: string) => {
    return Object.hasOwn(values, key) ? values[key] : ''
  })
  return rendered.replace(/\n{3,}/g, '\n\n').trim()
}

export function buildWhatsAppShareUrl(phone: string | undefined | null, message: string): string {
  const normalized = normalizeWhatsAppPhone(phone)
  const encoded = encodeURIComponent(message)
  if (!normalized) return `https://wa.me/?text=${encoded}`
  return `https://wa.me/${normalized}?text=${encoded}`
}

export function buildEventTimeLabel(startsAt: string, timezone: string): string {
  const date = new Date(startsAt)
  if (Number.isNaN(date.getTime())) return startsAt
  return `${date.toLocaleString('id-ID', {
    timeZone: timezone,
    dateStyle: 'full',
    timeStyle: 'short',
  })} (${timezone})`
}

export function buildTicketShareUrl(slug: string, token?: string, code?: string): string {
  const origin = typeof window !== 'undefined' ? window.location.origin : ''
  const base = `${origin}/e/${slug}`
  if (!token) return base
  const params = new URLSearchParams({ ticket: token })
  if (code) params.set('code', code)
  return `${base}#${params.toString()}`
}

export function buildSampleWhatsAppData(
  placeholders: WhatsAppPlaceholder[] = WHATSAPP_PLACEHOLDERS,
): WhatsAppTemplateData {
  const map: Record<string, string> = {}
  for (const p of placeholders) {
    map[p.key] = p.example
  }
  return map
}
