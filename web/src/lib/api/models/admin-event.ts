export type EventStatus = 'draft' | 'published' | 'closed' | 'cancelled' | 'archived'
export type EventRole = 'staff' | 'manager'

export interface EventLink {
  label: string
  url: string
}

export interface EventDraft {
  title: string
  slug: string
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
  enable_area_quota?: boolean
  ikhwan_capacity?: number | null
  akhwat_capacity?: number | null
  ikhwan_gate?: string
  akhwat_gate?: string
  allow_family_registration?: boolean
  max_tickets_per_contact?: number
  waitlist_offer_hours?: number
  is_private?: boolean
  is_series?: boolean
  require_approval?: boolean
  allow_reentry?: boolean
  consumption_enabled?: boolean
  consumption_portions_per_person?: number
  consumption_field_key?: string
  consumption_note?: string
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
  'not_checked_in' | 'checked_in' | 'checked_out' | 'revoked' | 'cancelled' | 'pending' | 'rejected'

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
  checked_out_at?: string | null
  checked_in_gate?: string
  reentry_count?: number
  status: CheckInCandidateStatus
}

export interface CheckInResult {
  registration_id?: string
  result: 'accepted' | 'already_checked_in' | 'checked_out'
  name: string
  checked_at: string
  checked_out_at?: string | null
  gate?: string
  session_title?: string
  reentry_count?: number
  message?: string
}

export type CheckInCorrectionAction = 'undo' | 'correction' | 'check_out'
export type CheckInAuditAction = CheckInCorrectionAction | 'reentry'

export interface CheckInCorrectionInput {
  registrationId: string
  action: CheckInCorrectionAction
  gate?: string
  reason?: string
}

export interface CheckInAuditLog {
  id: string
  event_id: string
  ticket_id?: string | null
  registration_id: string
  attendee_name?: string
  action: CheckInAuditAction
  actor_id: string
  actor_email: string
  acted_at: string
  gate: string
  reason?: string
  previous_checked_at?: string | null
  previous_gate?: string
  previous_status?: string
}

export interface CheckInAuditFilter {
  registration_id?: string
  action?: CheckInAuditAction | ''
  limit?: number
  offset?: number
}

export interface CheckInAuditList {
  items: CheckInAuditLog[]
  total: number
  limit: number
  offset: number
}

export interface EventStaffAssignment {
  user_id: string
  email: string
  role: EventRole
  assigned_gate: string
  assigned_session_id?: string | null
  assigned_session_title?: string
}

export interface StaffAssignInput {
  email: string
  role: EventRole
  assigned_gate?: string
  assigned_session_id?: string
}

export type ScanLogStatus =
  | 'accepted'
  | 'already_checked_in'
  | 'denied'
  | 'wrong_session'
  | 'wrong_event'
  | 'revoked'
  | 'checked_out'
  | 'reentered'
  | 'reentry_denied'

export type ScanLogMethod = 'qr' | 'code' | 'search'

export interface ScanLog {
  id: string
  event_id: string
  ticket_id?: string | null
  registration_id?: string | null
  session_id?: string | null
  session_title?: string
  scanned_by: string
  scanned_by_email: string
  scanned_at: string
  gate: string
  method: ScanLogMethod
  status: ScanLogStatus
  message?: string
  attendee_name?: string
}

export interface ScanLogFilter {
  status?: ScanLogStatus | ''
  gate?: string
  session_id?: string
  staff_id?: string
  limit?: number
  offset?: number
}

export interface ScanLogList {
  items: ScanLog[]
  total: number
  limit: number
  offset: number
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

export interface DailyRegistrationPoint {
  date: string
  count: number
}

export interface HourlyCheckInPoint {
  hour: string
  date: string
  label: string
  count: number
}

export interface EventReport {
  event_id: string
  timezone: string
  capacity: number
  registered: number
  checked_in: number
  no_show: number
  attendance_rate: number
  no_show_rate: number
  page_views: number
  conversion_rate: number
  new_attendees: number
  returning_attendees: number
  new_attendee_rate: number
  returning_attendee_rate: number
  daily_registrations: DailyRegistrationPoint[]
  hourly_check_ins: HourlyCheckInPoint[]
  generated_at: string
}

export interface SessionMonitorStat {
  session_id: string | null
  title: string
  gate: string
  capacity: number | null
  registered: number
  waitlist_offered: number
  checked_in: number
  checked_out: number
  ever_checked_in: number
  not_checked_in: number
  remaining_quota: number | null
  attendance_rate: number
}

export interface GateMonitorStat {
  gate: string
  checked_in: number
  accepted_scans: number
  duplicate_scans: number
  rejected_scans: number
  checked_out_scans: number
  total_scans: number
}

export interface StaffMonitorStat {
  user_id: string
  email: string
  role: string
  assigned_gate: string
  assigned_session_id: string | null
  assigned_session_title: string
  checked_in: number
  accepted_scans: number
  duplicate_scans: number
  rejected_scans: number
  checked_out_scans: number
  total_scans: number
  last_scan_at: string | null
}

export interface EventMonitor {
  event_id: string
  timezone: string
  capacity: number
  registered: number
  waitlist_offered: number
  checked_in: number
  checked_out: number
  ever_checked_in: number
  not_checked_in: number
  remaining_quota: number
  bookable: number
  attendance_rate: number
  sessions: SessionMonitorStat[]
  gates: GateMonitorStat[]
  staff: StaffMonitorStat[]
  generated_at: string
}

export interface ConsumptionSessionStat {
  session_id: string | null
  title: string
  active_registrations: number
  active_recipients: number
  total_portions: number
  cancelled_portions: number
}

export interface ConsumptionAreaStat {
  area: string
  active_registrations: number
  active_recipients: number
  total_portions: number
  cancelled_portions: number
}

export interface EventConsumptionSummary {
  event_id: string
  enabled: boolean
  portions_per_person: number
  field_key?: string
  note?: string
  source: 'default' | 'form_field'
  active_registrations: number
  family_registrations: number
  active_recipients: number
  total_portions: number
  cancelled_registrations: number
  cancelled_recipients: number
  cancelled_portions: number
  pending_registrations: number
  by_session: ConsumptionSessionStat[]
  by_area: ConsumptionAreaStat[]
  generated_at: string
}

export interface MealRedemptionRequest {
  credential: { code: string } | { token: string } | { registration_id: string }
  note?: string
}

export interface MealRedemptionResult {
  result: 'redeemed' | 'already_redeemed'
  redemption_id: string
  registration_id: string
  name: string
  area?: string
  session_title?: string
  portions: number
  method: ScanLogMethod
  redeemed_at: string
  redeemed_by_email?: string
  message?: string
}

export interface MealRedemptionItem {
  id: string
  event_id: string
  registration_id: string
  ticket_id: string
  attendee_name: string
  area?: string
  session_title?: string
  portions: number
  method: ScanLogMethod
  redeemed_by: string
  redeemed_by_email: string
  redeemed_at: string
  note?: string
}

export interface MealRedemptionSummary {
  event_id: string
  enabled: boolean
  total_entitled_recipients: number
  total_entitled_portions: number
  redeemed_recipients: number
  redeemed_portions: number
  remaining_recipients: number
  remaining_portions: number
  generated_at: string
}

export interface MealRedemptionList {
  summary: MealRedemptionSummary
  items: MealRedemptionItem[]
  total: number
  limit: number
  offset: number
}
