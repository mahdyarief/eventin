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

const UNKNOWN_STATUS_LABEL = 'Status belum tersedia'

const PHASE_LABELS: Record<SeriesMeetingPhase, string> = {
  upcoming: 'Mendatang',
  ongoing: 'Berlangsung',
  completed: 'Selesai',
  cancelled: 'Dibatalkan',
}

export function phaseLabel(phase: SeriesMeetingPhase): string {
  return PHASE_LABELS[phase] ?? UNKNOWN_STATUS_LABEL
}

const STATUS_LABELS: Record<SeriesAttendanceStatus, string> = {
  draft: 'Draf',
  cancelled_event: 'Acara dibatalkan',
  attended: 'Hadir',
  cancelled_registration: 'Pendaftaran dibatalkan',
  missed: 'Terlewat',
  upcoming: 'Mendatang',
  ongoing: 'Berlangsung',
}

export function attendanceStatusLabel(status: SeriesAttendanceStatus): string {
  return STATUS_LABELS[status] ?? UNKNOWN_STATUS_LABEL
}

const REGISTRATION_STATE_LABELS: Record<string, string> = {
  none: 'Belum mendaftar',
  pending: 'Menunggu persetujuan',
  approved: 'Disetujui',
  rejected: 'Ditolak',
  cancelled: 'Pendaftaran dibatalkan',
  revoked: 'Tiket dicabut',
  open: 'Pendaftaran dibuka',
  not_open: 'Pendaftaran belum dibuka',
  closed: 'Pendaftaran ditutup',
  full: 'Kuota penuh',
}

export function registrationStateLabel(state: string): string {
  return REGISTRATION_STATE_LABELS[state] ?? UNKNOWN_STATUS_LABEL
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
      return 'Materi susulan'
    default:
      return 'Khusus yang hadir'
  }
}

const REASON_LABELS: Record<string, string> = {
  public_open: 'Terbuka untuk umum',
  attended: 'Sudah hadir',
  catch_up_allowed: 'Materi susulan tersedia',
  requires_login: 'Perlu masuk ke akun',
  requires_attendance: 'Khusus yang hadir',
  requires_active_registration: 'Perlu pendaftaran aktif',
  private_event: 'Pertemuan privat',
  cancelled_event: 'Acara dibatalkan',
  draft_event: 'Belum diterbitkan',
  not_completed: 'Pertemuan belum selesai',
  not_registered: 'Belum terdaftar',
  no_checkin: 'Belum ada kehadiran tercatat',
  registration_cancelled: 'Pendaftaran dibatalkan',
  registration_pending: 'Menunggu persetujuan',
  registration_rejected: 'Pendaftaran ditolak',
  ticket_revoked: 'Tiket dicabut',
  registration_open: 'Pendaftaran dibuka',
  registration_not_open: 'Pendaftaran belum dibuka',
  registration_closed: 'Pendaftaran ditutup',
  event_full: 'Kuota penuh',
  identity_conflict: 'Konflik data peserta',
  // Legacy fallback keys
  attended_required: 'Khusus yang hadir',
  catch_up_requires_verified: 'Login terverifikasi untuk akses susulan',
  login_required: 'Perlu login terverifikasi',
  cancelled: 'Pertemuan dibatalkan',
  draft: 'Belum diterbitkan',
  not_eligible: 'Belum memenuhi syarat akses',
  full: 'Kuota penuh',
}

export function readableReason(reason?: string): string {
  if (!reason) return ''
  return REASON_LABELS[reason] ?? UNKNOWN_STATUS_LABEL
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
