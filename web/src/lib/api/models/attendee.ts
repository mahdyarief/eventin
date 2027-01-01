import type { ManagedEvent } from './admin-event'

export type AttendeeStatus =
  'checked_in' | 'checked_out' | 'not_checked_in' | 'revoked' | 'pending' | 'rejected'
export type AttendeeStatusFilter = 'all' | AttendeeStatus
export type RSVPStatus = 'pending' | 'attending' | 'not_attending'
export type ApprovalStatus = 'pending' | 'approved' | 'rejected'

export interface Attendee {
  id: string
  name: string
  email: string
  phone: string
  registration_group_id?: string | null
  session_id?: string | null
  session_title?: string
  area?: 'ikhwan' | 'akhwat' | ''
  assigned_gate?: string
  rsvp_status?: RSVPStatus
  rsvp_updated_at?: string | null
  approval_status?: ApprovalStatus
  approval_note?: string
  approved_at?: string | null
  rejected_at?: string | null
  invite_id?: string | null
  cancelled_at?: string | null
  created_at: string
  checked_at: string | null
  checked_out_at?: string | null
  checkin_status?: 'checked_in' | 'checked_out' | 'undone' | ''
  reentry_count?: number
  gate: string
  revoked_at: string | null
  revoked: boolean
  status: AttendeeStatus
}

export interface AttendeePayload {
  name: string
  email: string
  phone: string
  session_id?: string | null
  area?: 'ikhwan' | 'akhwat' | ''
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

export type AttendeeImportRowStatus =
  'valid' | 'imported' | 'invalid' | 'duplicate_file' | 'duplicate_existing' | 'over_quota'

export interface AttendeeImportRow {
  row: number
  name: string
  email: string
  phone: string
  status: AttendeeImportRowStatus
  reason: string
}

export interface AttendeeImportSummary {
  filename: string
  total_rows: number
  valid_count: number
  imported_count: number
  duplicate_count: number
  invalid_count: number
  over_quota_count: number
  capacity: number
  registered: number
  remaining: number
  rows: AttendeeImportRow[]
}

export type AttendeeBulkAction = 'revoke' | 'resend'

export interface AttendeeBulkPayload {
  action: AttendeeBulkAction
  registration_ids: string[]
}

export interface AttendeeBulkItem {
  id: string
  name?: string
  email?: string
  status: 'ok' | 'failed'
  reason?: string
  email_sent?: boolean
}

export interface AttendeeBulkResult {
  action: AttendeeBulkAction
  total: number
  success_count: number
  failed_count: number
  items: AttendeeBulkItem[]
}

export interface DirectoryAttendee {
  email: string
  name: string
  phone: string
  total_registrations: number
  checked_in_count: number
  revoked_count: number
  last_registered_at: string
}

export interface DirectoryAttendeeList {
  items: DirectoryAttendee[]
  total: number
  limit: number
  offset: number
}

export interface DirectoryRegistration {
  id: string
  event_id: string
  event_slug: string
  event_title: string
  starts_at: string
  timezone: string
  hijri_date?: string
  name: string
  phone: string
  created_at: string
  checked_at: string | null
  checked_out_at?: string | null
  checkin_status?: 'checked_in' | 'checked_out' | 'undone' | ''
  reentry_count?: number
  gate: string
  revoked_at: string | null
  revoked: boolean
  status: AttendeeStatus
}

export interface DirectoryAttendeeDetail {
  email: string
  name: string
  phone: string
  registrations: DirectoryRegistration[]
}
