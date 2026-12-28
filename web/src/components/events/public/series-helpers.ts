import { openOrDownloadPdf } from '@/components/events/admin/download-blob'
import type {
  MaterialOpenResult,
  PortalSeriesMaterial,
  SeriesAttendanceStatus,
  SeriesMeetingPhase,
  SeriesProgress,
} from '@/lib/api/models/portal-series'

export function formatMeetingDate(iso: string, timezone: string): string {
  const date = new Date(iso)
  const day = new Intl.DateTimeFormat('id-ID', {
    weekday: 'long',
    day: 'numeric',
    month: 'long',
    year: 'numeric',
    timeZone: timezone,
  }).format(date)
  const time = new Intl.DateTimeFormat('id-ID', {
    hour: '2-digit',
    minute: '2-digit',
    timeZoneName: 'short',
    timeZone: timezone,
  }).format(date)
  return `${day} · ${time}`
}

export function formatShortDateTime(iso: string, timezone?: string): string {
  return new Date(iso).toLocaleString('id-ID', {
    ...(timezone ? { timeZone: timezone } : {}),
    dateStyle: 'medium',
    timeStyle: 'short',
  })
}

export function formatProgressSummary(progress: SeriesProgress): string {
  const base = `hadir ${progress.attended_count}/${progress.total_sessions}`
  if (progress.total_sessions === 0) return `${base} · belum ada jadwal aktif`
  const pct =
    progress.attendance_percent === null ? '' : ` (${Math.round(progress.attendance_percent)}%)`
  if (!progress.certificate_enabled) return `${base}${pct}`
  const target = ` · target ${progress.threshold_percent}%`
  if (progress.remaining > 0) return `${base}${pct}${target} · perlu ${progress.remaining} lagi`
  return `${base}${pct}${target} · memenuhi syarat`
}

export function certificateStateLabel(progress: SeriesProgress, hasIssued: boolean): string {
  if (hasIssued) return 'Sertifikat terbit'
  if (!progress.certificate_enabled) return 'Sertifikat dinonaktifkan'
  if (progress.total_sessions === 0) return 'Belum ada pertemuan aktif'
  if (progress.eligible) return 'Memenuhi syarat, menunggu terbit'
  return `Perlu ${progress.remaining} hadir lagi`
}

const PHASE_LABELS: Record<SeriesMeetingPhase, string> = {
  upcoming: 'Mendatang',
  ongoing: 'Berlangsung',
  completed: 'Selesai',
  cancelled: 'Dibatalkan',
}

export function phaseLabel(phase: SeriesMeetingPhase): string {
  return PHASE_LABELS[phase] ?? phase
}

const STATUS_LABELS: Record<SeriesAttendanceStatus, string> = {
  draft: 'Draf',
  cancelled_event: 'Acara dibatalkan',
  attended: 'Hadir',
  cancelled_registration: 'Batal peserta',
  missed: 'Terlewat',
  upcoming: 'Mendatang',
  ongoing: 'Berlangsung',
}

export function attendanceStatusLabel(status: SeriesAttendanceStatus): string {
  return STATUS_LABELS[status] ?? status
}

export function statusBadgeVariant(
  status: SeriesAttendanceStatus,
): 'primary' | 'secondary' | 'destructive' | 'outline' {
  switch (status) {
    case 'attended':
      return 'primary'
    case 'missed':
    case 'cancelled_event':
    case 'cancelled_registration':
      return 'destructive'
    case 'ongoing':
      return 'secondary'
    default:
      return 'outline'
  }
}

export function policyLabel(policy: PortalSeriesMaterial['access_policy']): string {
  switch (policy) {
    case 'public':
      return 'Publik'
    case 'catch_up':
      return 'Susulan (catch-up)'
    default:
      return 'Khusus yang hadir'
  }
}

const REASON_LABELS: Record<string, string> = {
  attended_required: 'Khusus yang hadir',
  catch_up_requires_verified: 'Login terverifikasi untuk akses susulan',
  login_required: 'Perlu login terverifikasi',
  private_event: 'Pertemuan privat',
  cancelled: 'Pertemuan dibatalkan',
  draft: 'Belum diterbitkan',
  not_eligible: 'Belum memenuhi syarat akses',
  registration_closed: 'Pendaftaran ditutup',
  registration_not_open: 'Pendaftaran belum dibuka',
  full: 'Kuota penuh',
}

export function readableReason(reason?: string): string {
  if (!reason) return ''
  return REASON_LABELS[reason] ?? reason
}

export function isMeetingRegistrable(registrationState: string, phase: SeriesMeetingPhase) {
  if (phase === 'cancelled' || phase === 'completed') return false
  const normalized = registrationState.toLowerCase()
  return normalized === 'open' || normalized === 'terbuka'
}

export function isSafeHttpsUrl(raw: string): boolean {
  try {
    const parsed = new URL(raw)
    return parsed.protocol === 'https:'
  } catch {
    return false
  }
}

export function presentMaterialResult(result: MaterialOpenResult): void {
  if (result.kind === 'pdf') {
    openOrDownloadPdf(result.blob, result.filename)
    return
  }
  if (!isSafeHttpsUrl(result.url)) {
    throw new Error('Tautan materi tidak valid atau bukan HTTPS.')
  }
  window.open(result.url, '_blank', 'noopener,noreferrer')
}

export function httpStatusOf(error: unknown): number | undefined {
  return (error as { response?: { status?: number } } | null)?.response?.status
}
