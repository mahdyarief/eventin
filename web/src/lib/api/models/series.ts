import type { ISO8601DateString } from '@/types/time'

export interface EventSeriesItem {
  series_id: string
  event_id: string
  position: number
  slug: string
  title: string
  starts_at: ISO8601DateString
  timezone: string
  status: string
}

export interface EventSeries {
  id: string
  created_at: ISO8601DateString
  updated_at: ISO8601DateString
  deleted_at?: ISO8601DateString | null
  slug: string
  title: string
  description: string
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
