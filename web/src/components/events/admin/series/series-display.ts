import type { MaterialAccessPolicy, EventMaterialType } from '@/lib/api/models/material'
import type { SeriesMatrixCellStatus } from '@/lib/api/models/series'

export type SeriesDetailTab = 'meetings' | 'materials' | 'participants' | 'certificates'

export const SERIES_DETAIL_TABS: ReadonlyArray<{ value: SeriesDetailTab; label: string }> = [
  { value: 'meetings', label: 'Pertemuan' },
  { value: 'materials', label: 'Materi' },
  { value: 'participants', label: 'Peserta' },
  { value: 'certificates', label: 'Sertifikat' },
]

export function isSeriesDetailTab(value: unknown): value is SeriesDetailTab {
  return (
    value === 'meetings' ||
    value === 'materials' ||
    value === 'participants' ||
    value === 'certificates'
  )
}

export const ACCESS_POLICY_META: Record<
  MaterialAccessPolicy,
  { label: string; shortLabel: string; description: string; badgeClass: string }
> = {
  attended: {
    label: 'Khusus yang hadir',
    shortLabel: 'Hadir',
    description: 'Hanya terbuka bagi jamaah dengan bukti hadir sah di pertemuan ini.',
    badgeClass: 'border-border bg-muted text-foreground',
  },
  catch_up: {
    label: 'Bisa susulan (peserta seri)',
    shortLabel: 'Susulan',
    description:
      'Terbuka untuk yang hadir dan peserta aktif seri yang melewatkan pertemuan setelah selesai.',
    badgeClass:
      'border-amber-300 bg-amber-50 text-amber-800 dark:border-amber-800 dark:bg-amber-950/40 dark:text-amber-300',
  },
  public: {
    label: 'Publik',
    shortLabel: 'Publik',
    description: 'Terbuka untuk semua pengunjung pada acara non-privat di seri publik.',
    badgeClass:
      'border-teal-300 bg-teal-50 text-teal-800 dark:border-teal-800 dark:bg-teal-950/40 dark:text-teal-300',
  },
}

export function getAccessPolicyMeta(policy?: MaterialAccessPolicy) {
  return ACCESS_POLICY_META[policy ?? 'attended'] ?? ACCESS_POLICY_META.attended
}

export const MATERIAL_TYPE_LABEL: Record<EventMaterialType, string> = {
  pdf: 'PDF',
  recording: 'Rekaman',
}

export interface MatrixStatusMeta {
  label: string
  shortLabel: string
  cellClass: string
}

export const MATRIX_STATUS_ORDER: ReadonlyArray<SeriesMatrixCellStatus> = [
  'attended',
  'missed',
  'upcoming',
  'ongoing',
  'cancelled_registration',
  'cancelled_event',
  'draft',
]

export const MATRIX_STATUS_META: Record<SeriesMatrixCellStatus, MatrixStatusMeta> = {
  attended: {
    label: 'Hadir',
    shortLabel: 'Hadir',
    cellClass:
      'border-teal-300 bg-teal-50 text-teal-800 dark:border-teal-800 dark:bg-teal-950/50 dark:text-teal-200',
  },
  missed: {
    label: 'Absen',
    shortLabel: 'Absen',
    cellClass:
      'border-rose-300 bg-rose-50 text-rose-800 dark:border-rose-800 dark:bg-rose-950/50 dark:text-rose-200',
  },
  upcoming: {
    label: 'Belum mulai',
    shortLabel: 'Nanti',
    cellClass: 'border-border bg-muted/40 text-muted-foreground',
  },
  ongoing: {
    label: 'Berlangsung',
    shortLabel: 'Jalan',
    cellClass:
      'border-sky-300 bg-sky-50 text-sky-800 dark:border-sky-800 dark:bg-sky-950/50 dark:text-sky-200',
  },
  cancelled_registration: {
    label: 'Batal peserta',
    shortLabel: 'Batal',
    cellClass:
      'border-amber-300 bg-amber-50 text-amber-800 dark:border-amber-800 dark:bg-amber-950/50 dark:text-amber-200',
  },
  cancelled_event: {
    label: 'Acara batal',
    shortLabel: 'Dibatalkan',
    cellClass: 'border-dashed border-border bg-muted/20 text-muted-foreground line-through',
  },
  draft: {
    label: 'Draf',
    shortLabel: 'Draf',
    cellClass: 'border-dashed border-border bg-background text-muted-foreground',
  },
}

export const EVENT_STATUS_LABEL: Record<string, string> = {
  draft: 'Draf',
  published: 'Terbit',
  closed: 'Ditutup',
  cancelled: 'Dibatalkan',
  archived: 'Diarsipkan',
}

export function formatEventStatus(status: string) {
  return EVENT_STATUS_LABEL[status] ?? status
}

export function formatSeriesDate(value?: string | null, timeZone?: string) {
  if (!value) return '-'
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return value
  try {
    return new Intl.DateTimeFormat('id-ID', {
      day: '2-digit',
      month: 'short',
      year: 'numeric',
      hour: '2-digit',
      minute: '2-digit',
      timeZone: timeZone || undefined,
    }).format(date)
  } catch {
    return new Intl.DateTimeFormat('id-ID', {
      day: '2-digit',
      month: 'short',
      year: 'numeric',
      hour: '2-digit',
      minute: '2-digit',
    }).format(date)
  }
}

export function safeFilePart(value: string, fallback: string) {
  const cleaned = value
    .trim()
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-+|-+$/g, '')
  return cleaned || fallback
}

export function formatFileSize(bytes: number) {
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`
}

export function isStartedNotCompleted(item: {
  starts_at?: string | null
  completed_at?: string | null
  status: string
}) {
  if (item.completed_at || item.status === 'archived' || item.status === 'draft') return false
  if (item.status === 'cancelled' || !item.starts_at) return false
  const startsMs = new Date(item.starts_at).getTime()
  return Number.isFinite(startsMs) && startsMs <= Date.now()
}

export interface SeriesVisibilityMeta {
  isPublic: boolean
  label: string
  reasonText: string
}

const VISIBILITY_REASON_LABELS: Record<string, string> = {
  public: 'Seri tampil pada halaman publik.',
  series_hidden: 'Visibilitas seri disetel tersembunyi.',
  has_private_non_draft_meeting: 'Disembunyikan otomatis karena ada pertemuan privat non-draf.',
}

export function getSeriesVisibilityMeta(series: {
  is_public?: boolean
  effective_visibility?: 'public' | 'hidden'
  visibility_reason?: string
}): SeriesVisibilityMeta {
  const isPublic = series.effective_visibility
    ? series.effective_visibility === 'public'
    : Boolean(series.is_public)
  const reasonKey = series.visibility_reason ?? (isPublic ? 'public' : 'series_hidden')
  return {
    isPublic,
    label: isPublic ? 'Publik' : 'Tersembunyi',
    reasonText: VISIBILITY_REASON_LABELS[reasonKey] ?? VISIBILITY_REASON_LABELS.series_hidden,
  }
}
