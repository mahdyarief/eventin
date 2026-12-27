import type { EmailJobKind, EmailJobStatus } from '@/lib/api/models/email'

export const EMAIL_JOB_STATUS_LABELS: Record<EmailJobStatus, string> = {
  pending: 'Menunggu',
  processing: 'Memproses',
  sent: 'Terkirim',
  failed: 'Gagal',
}

export const EMAIL_JOB_STATUS_VARIANTS: Record<
  EmailJobStatus,
  'secondary' | 'warning' | 'success' | 'destructive'
> = {
  pending: 'secondary',
  processing: 'warning',
  sent: 'success',
  failed: 'destructive',
}

export const EMAIL_JOB_STATUS_OPTIONS: ReadonlyArray<[EmailJobStatus | undefined, string]> = [
  [undefined, 'Semua'],
  ['pending', 'Menunggu'],
  ['processing', 'Memproses'],
  ['sent', 'Terkirim'],
  ['failed', 'Gagal'],
]

export const EMAIL_JOB_KIND_LABELS: Record<EmailJobKind, string> = {
  ticket: 'Tiket',
  family_tickets: 'Tiket keluarga',
  recovery: 'Pemulihan tiket',
  waitlist_offer: 'Tawaran antrean',
  rejection: 'Penolakan',
  generic: 'Umum',
  reminder_h1: 'Pengingat H-1',
  reminder_soon: 'Pengingat menjelang acara',
  announcement: 'Pengumuman',
}

export const EMAIL_JOB_KIND_OPTIONS: ReadonlyArray<[EmailJobKind, string]> = Object.entries(
  EMAIL_JOB_KIND_LABELS,
).map(([value, label]) => [value as EmailJobKind, label])

export function formatEmailJobKind(kind: string) {
  return EMAIL_JOB_KIND_LABELS[kind as EmailJobKind] ?? kind
}

export function formatEmailJobTime(value?: string | null) {
  if (!value) return '—'
  return new Date(value).toLocaleString('id-ID', {
    dateStyle: 'medium',
    timeStyle: 'short',
  })
}
