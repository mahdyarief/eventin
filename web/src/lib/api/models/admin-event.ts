export type EventStatus = 'draft' | 'published' | 'closed' | 'cancelled' | 'archived'
export type EventRole = 'staff' | 'manager'

export interface EventLink {
  label: string
  url: string
}

export interface EventDraft {
  title: string
  slug: string
  speaker: string
  speaker_id?: string | null
  location: string
  location_id?: string | null
  location_maps_url?: string
  gate: string
  starts_at: string
  timezone: string
  registration_opens_at: string
  registration_closes_at: string
  capacity: number
  enable_area_quota?: boolean
  ikhwan_capacity?: number | null
  akhwat_capacity?: number | null
  ikhwan_gate?: string
  akhwat_gate?: string
  allow_family_registration?: boolean
  max_tickets_per_contact?: number
  waitlist_offer_hours?: number
  is_private?: boolean
  require_approval?: boolean
  status: EventStatus
  description_html?: string
  theme_color?: string
  cta_text?: string
  extra_links?: EventLink[]
  ticket_holder_info?: string
  whatsapp_template?: string
}

export interface ManagedEvent extends EventDraft {
  id: string
  registered: number
  ikhwan_registered?: number
  akhwat_registered?: number
  waitlist_offered?: number
  waitlist_waiting?: number
  pending_approvals?: number
  checked_in: number
  page_views?: number
  conversion_rate?: number
  role: EventRole
  banner_url?: string
  cancelled_at?: string | null
  cancel_reason?: string
  archived_at?: string | null
}

export interface CheckInRequest {
  requestId?: string
  credential: { code: string } | { token: string } | { registration_id: string }
  gate: string
}

export type CheckInCandidateStatus =
  'not_checked_in' | 'checked_in' | 'revoked' | 'cancelled' | 'pending' | 'rejected'

export interface CheckInCandidate {
  id: string
  name: string
  phone: string
  session_title?: string
  area?: string
  gate?: string
  approval_status: string
  cancelled_at?: string | null
  revoked: boolean
  checked_at?: string | null
  checked_in_gate?: string
  status: CheckInCandidateStatus
}

export interface CheckInResult {
  result: 'accepted' | 'already_checked_in'
  name: string
  checked_at: string
}

export interface DuplicateEventInput {
  title?: string
  slug?: string
  starts_at?: string
}

export type RecurrenceFrequency = 'weekly' | 'monthly'

export interface CreateRecurrencesInput {
  frequency: RecurrenceFrequency
  interval: number
  count?: number
  until?: string
  title?: string
}

export interface EventSession {
  id: string
  event_id: string
  title: string
  starts_at: string
  ends_at: string
  location: string
  speaker: string
  gate?: string
  capacity?: number | null
  registered?: number
  sort_order: number
}

export interface EventSessionInput {
  title: string
  starts_at: string
  ends_at: string
  location: string
  speaker: string
  gate?: string
  capacity?: number | null
  sort_order: number
}
