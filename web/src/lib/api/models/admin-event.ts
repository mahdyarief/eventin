export type EventStatus = 'draft' | 'published' | 'closed'
export type EventRole = 'staff' | 'manager'

export interface EventDraft {
  title: string
  slug: string
  speaker: string
  location: string
  gate: string
  starts_at: string
  timezone: string
  registration_opens_at: string
  registration_closes_at: string
  capacity: number
  status: EventStatus
}

export interface ManagedEvent extends EventDraft {
  id: string
  registered: number
  checked_in: number
  role: EventRole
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
