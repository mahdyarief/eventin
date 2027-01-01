export type SeriesAccessPolicy = 'public' | 'attended' | 'catch_up'

export type SeriesMaterialType = 'pdf' | 'recording'

export type SeriesMeetingPhase = 'upcoming' | 'ongoing' | 'completed' | 'cancelled'

export type SeriesAttendanceStatus =
  | 'draft'
  | 'cancelled_event'
  | 'attended'
  | 'cancelled_registration'
  | 'missed'
  | 'upcoming'
  | 'ongoing'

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

export interface PortalSeriesMaterial {
  id: string
  title: string
  material_type: SeriesMaterialType
  access_policy: SeriesAccessPolicy
  can_open: boolean
  reason?: string
  last_accessed_at?: string | null
}

export interface PublicSeriesMeeting {
  event_id?: string
  position: number
  slug: string
  title: string
  speaker?: string
  location?: string
  starts_at: string
  timezone: string
  hijri_date?: string
  price?: number
  status?: string
  is_archived?: boolean
  phase: SeriesMeetingPhase
  registration_state: string
  reason?: string
  materials: PortalSeriesMaterial[]
}

export interface PublicSeriesDetail {
  id?: string
  title: string
  slug: string
  description: string
  syllabus: string
  effective_visibility?: 'public' | 'hidden'
  visibility_reason?: string
  certificate_enabled: boolean
  threshold_percent: number
  meetings: PublicSeriesMeeting[]
}

export interface MemberSeriesCertificate {
  id: string
  certificate_number: string
  issued_at: string
  attended_count?: number
  total_sessions?: number
  attendance_percent?: number | null
  threshold_percent?: number
  attendee_name?: string
}

export interface MemberSeriesNextMeeting {
  event_id?: string
  position: number
  slug?: string
  title: string
  starts_at: string
  timezone: string
  hijri_date?: string
  price?: number
}

export interface MemberSeriesPersonSummary {
  person_ref: string
  name: string
  progress: SeriesProgress
  missed_count: number
  unread_missed_count: number
  next_meeting?: MemberSeriesNextMeeting | null
  certificate?: MemberSeriesCertificate | null
  identity_conflict?: boolean
}

export interface MemberSeriesSummary {
  id: string
  title: string
  slug?: string
  people: MemberSeriesPersonSummary[]
}

export interface MemberSeriesMeeting {
  event_id: string
  position: number
  slug?: string
  title: string
  speaker?: string
  location?: string
  starts_at: string
  timezone: string
  hijri_date?: string
  price?: number
  phase?: SeriesMeetingPhase
  status: SeriesAttendanceStatus
  registration_state: string
  reason?: string
  is_private?: boolean
  materials: PortalSeriesMaterial[]
}

export interface MemberSeriesDetail {
  series_id: string
  title: string
  slug?: string | null
  syllabus: string
  person_ref: string
  name: string
  identity_conflict?: boolean
  progress: SeriesProgress
  meetings: MemberSeriesMeeting[]
  certificate?: MemberSeriesCertificate | null
}

export type MaterialOpenResult =
  { kind: 'pdf'; blob: Blob; filename: string } | { kind: 'url'; url: string }
