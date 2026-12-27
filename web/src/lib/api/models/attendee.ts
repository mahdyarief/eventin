import type { ManagedEvent } from './admin-event'

export type AttendeeStatus = 'checked_in' | 'not_checked_in' | 'revoked'
export type AttendeeStatusFilter = 'all' | AttendeeStatus

export interface Attendee {
  id: string
  name: string
  email: string
  phone: string
  created_at: string
  checked_at: string | null
  gate: string
  revoked_at: string | null
  revoked: boolean
  status: AttendeeStatus
}

export interface AttendeePayload {
  name: string
  email: string
  phone: string
}

export interface IssuedTicket {
  qr: string
  name: string
  code: string
  token: string
  event: ManagedEvent
  email_sent: boolean
}

export interface AttendeeCreated {
  attendee: Attendee
  ticket: IssuedTicket
}
