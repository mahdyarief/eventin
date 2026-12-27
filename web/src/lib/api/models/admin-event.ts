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
  allow_family_registration?: boolean
  max_tickets_per_contact?: number
  status: EventStatus
  description_html?: string
  theme_color?: string
  cta_text?: string
  extra_links?: EventLink[]
  ticket_holder_info?: string
}

export interface ManagedEvent extends EventDraft {
  id: string
  registered: number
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
  credential: { code: string } | { token: string }
  gate: string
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
  sort_order: number
}

export interface EventSessionInput {
  title: string
  starts_at: string
  ends_at: string
  location: string
  speaker: string
  sort_order: number
}
