import type { ApiItemResponse } from '@/types/api'
import { api } from '../client-fetch'
import type { EventLink, EventSession } from '../models/admin-event'
import type { EventFormField } from '../models/event-form'
import type { InvitePreview } from '../models/invite'
import type { WaitlistEntry, WaitlistJoinRequest, WaitlistOfferPreview } from '../models/waitlist'

export interface PublicEvent {
  id: string
  slug: string
  title: string
  subtitle?: string
  organizer_name?: string
  /** Shown verbatim instead of the computed Hijri date. */
  hijri_date?: string
  /** Free-text end of the event, e.g. "Dzuhur". */
  end_time_label?: string
  require_phone?: boolean
  /** Admission price (HTM) in whole rupiah; 0 is free. */
  price?: number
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
  registered: number
  enable_area_quota?: boolean
  ikhwan_capacity?: number | null
  akhwat_capacity?: number | null
  ikhwan_gate?: string
  akhwat_gate?: string
  ikhwan_registered?: number
  akhwat_registered?: number
  allow_family_registration?: boolean
  max_tickets_per_contact?: number
  waitlist_offer_hours?: number
  waitlist_offered?: number
  waitlist_waiting?: number
  is_private?: boolean
  is_series?: boolean
  series?: { slug: string; title: string; position: number } | null
  require_approval?: boolean
  status: 'published' | 'closed' | 'cancelled' | 'archived'
  banner_url?: string
  description_html?: string
  theme_color?: string
  cta_text?: string
  extra_links?: EventLink[]
  ticket_holder_info?: string
  whatsapp_template?: string
  cancelled_at?: string | null
  cancel_reason?: string
  archived_at?: string | null
  sessions?: EventSession[]
  form_fields?: EventFormField[]
}

export type RSVPStatus = 'pending' | 'attending' | 'not_attending'

export interface Ticket {
  name?: string
  qr: string
  code: string
  token?: string
  session_id?: string | null
  session_title?: string
  area?: 'ikhwan' | 'akhwat' | ''
  gate?: string
  rsvp_status?: RSVPStatus
  rsvp_updated_at?: string | null
  approval_status?: 'pending' | 'approved' | 'rejected'
  pending_approval?: boolean
  cancelled_at?: string | null
  checked_at?: string | null
  event: PublicEvent
  email_sent?: boolean
  ticket_holder_info?: string
}

export interface TicketRSVPState {
  name: string
  rsvp_status: RSVPStatus
  rsvp_updated_at?: string | null
  cancelled_at?: string | null
  session_title?: string
  area?: 'ikhwan' | 'akhwat' | ''
  gate?: string
}

export interface Registration {
  name: string
  email: string
  phone?: string
  session_id?: string | null
  area?: 'ikhwan' | 'akhwat' | ''
  invite_code?: string
  invite_token?: string
  answers?: Record<string, unknown>
}

export interface FamilyMemberInput {
  name: string
  area?: 'ikhwan' | 'akhwat' | ''
}

export interface FamilyRegistration {
  email: string
  phone?: string
  members: string[]
  member_items?: FamilyMemberInput[]
  session_id?: string | null
  area?: 'ikhwan' | 'akhwat' | ''
  invite_code?: string
  invite_token?: string
  answers?: Record<string, unknown>
}

export interface FamilyTicketBatch {
  group_id: string
  email: string
  event: PublicEvent
  tickets: Ticket[]
  pending_approval?: boolean
  email_sent: boolean
}

const path = '/api/v1/events'
const eventPath = (slug: string) => path + '/' + encodeURIComponent(slug)

export const publicEvents = {
  list: () => api.get<ApiItemResponse<PublicEvent[]>>(path),
  detail: (slug: string) => api.get<ApiItemResponse<PublicEvent>>(eventPath(slug)),
  recordView: (slug: string) =>
    api.post<ApiItemResponse<{ recorded: boolean }>>(eventPath(slug) + '/views'),
  register: (slug: string, body: Registration, idempotencyKey?: string) =>
    api.post<ApiItemResponse<Ticket>>(
      eventPath(slug) + '/registrations',
      body,
      idempotencyKey ? { headers: { 'X-Idempotency-Key': idempotencyKey } } : undefined,
    ),
  registerFamily: (slug: string, body: FamilyRegistration, idempotencyKey?: string) =>
    api.post<ApiItemResponse<FamilyTicketBatch>>(
      eventPath(slug) + '/family-registrations',
      body,
      idempotencyKey ? { headers: { 'X-Idempotency-Key': idempotencyKey } } : undefined,
    ),
  previewInvite: (slug: string, body: { code?: string; token?: string }) =>
    api.post<ApiItemResponse<InvitePreview>>(eventPath(slug) + '/invite-preview', body),
  request: (slug: string, email: string) =>
    api.post(eventPath(slug) + '/ticket-requests', { email }),
  replace: (slug: string, token: string) =>
    api.post<ApiItemResponse<Ticket>>(eventPath(slug) + '/ticket-replacements', { token }),
  preview: (slug: string, token: string) =>
    api.post<
      ApiItemResponse<{
        name?: string
        qr: string
        ticket_holder_info?: string
        session_title?: string
        area?: 'ikhwan' | 'akhwat' | ''
        gate?: string
        rsvp_status?: RSVPStatus
        rsvp_updated_at?: string | null
        checked_at?: string | null
      }>
    >(eventPath(slug) + '/ticket-preview', { token }),
  downloadPdf: (slug: string, token: string, code?: string) =>
    api.post<Blob>(eventPath(slug) + '/ticket-pdf', { token, code }, { responseType: 'blob' }),
  updateRsvp: (slug: string, token: string, rsvp_status: Exclude<RSVPStatus, 'pending'>) =>
    api.post<ApiItemResponse<TicketRSVPState>>(eventPath(slug) + '/ticket-rsvp', {
      token,
      rsvp_status,
    }),
  cancelTicket: (slug: string, token: string) =>
    api.post<ApiItemResponse<TicketRSVPState>>(eventPath(slug) + '/ticket-cancel', { token }),
  joinWaitlist: (slug: string, body: WaitlistJoinRequest) =>
    api.post<ApiItemResponse<WaitlistEntry>>(eventPath(slug) + '/waitlist', body),
  previewWaitlistOffer: (slug: string, token: string) =>
    api.post<ApiItemResponse<WaitlistOfferPreview>>(eventPath(slug) + '/waitlist/preview', {
      token,
    }),
  claimWaitlistOffer: (slug: string, token: string) =>
    api.post<ApiItemResponse<Ticket>>(eventPath(slug) + '/waitlist/claim', { token }),
}
