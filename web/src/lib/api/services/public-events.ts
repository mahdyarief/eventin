import type { ApiItemResponse } from '@/types/api'
import { api } from '../client-fetch'
import type { EventLink, EventSession } from '../models/admin-event'
import type { EventFormField } from '../models/event-form'

export interface PublicEvent {
  id: string
  slug: string
  title: string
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
  checked_in: number
  status: 'published' | 'closed' | 'cancelled' | 'archived'
  banner_url?: string
  description_html?: string
  theme_color?: string
  cta_text?: string
  extra_links?: EventLink[]
  ticket_holder_info?: string
  cancelled_at?: string | null
  cancel_reason?: string
  archived_at?: string | null
  sessions?: EventSession[]
  form_fields?: EventFormField[]
}

export interface Ticket {
  name?: string
  qr: string
  code: string
  event: PublicEvent
  email_sent?: boolean
  ticket_holder_info?: string
}

export interface Registration {
  name: string
  email: string
  phone?: string
  answers?: Record<string, unknown>
}

const path = '/api/v1/events'
const eventPath = (slug: string) => path + '/' + encodeURIComponent(slug)

export const publicEvents = {
  list: () => api.get<ApiItemResponse<PublicEvent[]>>(path),
  detail: (slug: string) => api.get<ApiItemResponse<PublicEvent>>(eventPath(slug)),
  recordView: (slug: string) =>
    api.post<ApiItemResponse<{ recorded: boolean }>>(eventPath(slug) + '/views'),
  register: (slug: string, body: Registration) =>
    api.post<ApiItemResponse<Ticket>>(eventPath(slug) + '/registrations', body),
  request: (slug: string, email: string) =>
    api.post(eventPath(slug) + '/ticket-requests', { email }),
  replace: (slug: string, token: string) =>
    api.post<ApiItemResponse<Ticket>>(eventPath(slug) + '/ticket-replacements', { token }),
  preview: (slug: string, token: string) =>
    api.post<ApiItemResponse<{ qr: string; ticket_holder_info?: string }>>(
      eventPath(slug) + '/ticket-preview',
      { token },
    ),
}
