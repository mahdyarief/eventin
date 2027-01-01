import type { ISO8601DateString } from '@/types/time'

import type { EventMaterial } from './material'

export interface EventSeriesItem {
  series_id: string
  event_id: string
  position: number
  slug: string
  title: string
  starts_at: ISO8601DateString
  timezone: string
  hijri_date?: string
  status: string
  completed_at?: ISO8601DateString | null
}

export interface EventSeries {
  id: string
  created_at: ISO8601DateString
  updated_at: ISO8601DateString
  deleted_at?: ISO8601DateString | null
  slug: string
  title: string
  description: string
  syllabus?: string
  is_public?: boolean
  effective_visibility?: 'public' | 'hidden'
  visibility_reason?: string
  certificate_threshold_percent: number
  certificate_enabled: boolean
  certificate_signer_name: string
  certificate_signer_title: string
  theme_color: string
  events_count: number
  certificates_count: number
  events?: EventSeriesItem[]
}

export interface EventSeriesLink {
  event_id: string
  series_id: string
  series_title: string
}

export interface SeriesCertificate {
  id: string
  series_id: string
  email: string
  attendee_name: string
  attended_count: number
  total_sessions: number
  attendance_percent: number
  certificate_number: string
  issued_at: ISO8601DateString
}

export interface IssueCertificatesResult {
  certificates: SeriesCertificate[]
  issued_count: number
  skipped_count: number
  total_certificates: number
}

export interface SeriesAttendanceRow {
  email: string
  name: string
  attended_count: number
  total_sessions: number
  attendance_percent: number
  eligible: boolean
  certificate_id?: string
  certificate_number?: string
  issued_at?: ISO8601DateString
  attended_event_ids: string[]
}

export interface SeriesAttendanceSummary {
  series_id: string
  title: string
  total_sessions: number
  required_sessions: number
  certificate_threshold_percent: number
  certificate_enabled: boolean
  eligible_count: number
  issued_count: number
  rows: SeriesAttendanceRow[]
}

export type SeriesMatrixCellStatus =
  | 'draft'
  | 'cancelled_event'
  | 'attended'
  | 'cancelled_registration'
  | 'missed'
  | 'upcoming'
  | 'ongoing'

export interface SeriesMatrixColumn {
  event_id: string
  position: number
  title: string
  slug: string
  starts_at: ISO8601DateString
  timezone: string
  hijri_date?: string
  status: string
  completed_at?: ISO8601DateString | null
}

export interface SeriesMatrixCell {
  event_id: string
  status: SeriesMatrixCellStatus
  registration_state?: string
  registration_id?: string | null
  reason?: string
  checked_in_at?: ISO8601DateString | null
  check_in_status?: string | null
}

export interface SeriesProgress {
  attended_count: number
  total_sessions: number
  completed_count: number
  attendance_percent: number | null
  threshold_percent: number
  required_sessions: number
  remaining: number
  eligible: boolean
  certificate_enabled: boolean
}

export interface SeriesMatrixRow {
  person_ref: string
  email: string
  name: string
  identity_conflict?: boolean
  progress: SeriesProgress
  certificate_id?: string | null
  certificate_number?: string | null
  issued_at?: ISO8601DateString | null
  cells: Record<string, SeriesMatrixCell>
}

export interface SeriesMatrixResponse {
  series_id: string
  columns: SeriesMatrixColumn[]
  rows: SeriesMatrixRow[]
  total: number
  limit: number
  offset: number
}

export interface SeriesMaterialGroup {
  event_id: string
  position: number
  title: string
  status?: string
  starts_at?: ISO8601DateString
  materials: EventMaterial[]
}

export interface SeriesMaterialsResponse {
  series_id: string
  syllabus: string
  groups: SeriesMaterialGroup[]
}

export interface SeriesRecurrencePreviewItem {
  title: string
  slug: string
  starts_at: ISO8601DateString
  local_date?: string
  timezone: string
  registration_opens_at?: ISO8601DateString | null
  registration_closes_at?: ISO8601DateString | null
  sessions_count?: number
  conflict: boolean
  conflict_reason?: string
  position: number
}

export interface SeriesRecurrencePreview {
  source_event_id: string
  frequency?: string
  interval?: number
  count?: number
  timezone?: string
  preview_hash: string
  has_conflicts: boolean
  items: SeriesRecurrencePreviewItem[]
}

export interface SeriesRecurrenceCommitResult {
  created_event_ids: string[]
  items: EventSeriesItem[]
}
