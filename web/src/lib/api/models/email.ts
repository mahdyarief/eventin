export interface EmailPlaceholder {
  key: string
  label: string
  description: string
  example: string
}

export interface EmailTemplateView {
  event_id?: string
  subject: string
  body_html: string
  default_subject: string
  default_body_html: string
  preview_subject: string
  preview_html: string
  is_custom: boolean
  placeholders: EmailPlaceholder[]
  updated_at?: string | null
}

export interface EmailTemplateRequest {
  subject: string
  body_html: string
  reset?: boolean
}

export interface EmailTemplatePreviewResponse {
  subject: string
  html: string
  text: string
}

export type EmailJobStatus = 'pending' | 'processing' | 'sent' | 'failed'

export type EmailJobKind =
  | 'ticket'
  | 'family_tickets'
  | 'recovery'
  | 'waitlist_offer'
  | 'rejection'
  | 'generic'
  | 'reminder_h1'
  | 'reminder_soon'
  | 'announcement'

export interface EmailJob {
  id: string
  event_id?: string
  event_title?: string
  registration_id?: string
  kind: string
  recipient: string
  subject: string
  status: EmailJobStatus
  attempts: number
  max_attempts: number
  next_attempt_at: string
  locked_at?: string | null
  sent_at?: string | null
  last_error: string
  created_at: string
  updated_at: string
}

export interface EmailJobHistoryFilter {
  status?: EmailJobStatus
  kind?: EmailJobKind
  event_id?: string
  q?: string
  limit?: number
  offset?: number
}

export interface EmailJobHistoryPage {
  items: EmailJob[]
  total: number
  limit: number
  offset: number
}

export interface ReminderStatusItem {
  kind: string
  label: string
  scheduled_at?: string | null
  pending: number
  processing: number
  sent: number
  failed: number
}

export interface EventReminderStatus {
  event_id: string
  starts_at: string
  timezone: string
  active_attendees: number
  reminders: ReminderStatusItem[]
}

export interface ReminderSyncResult {
  inserted: number
  updated: number
  deleted: number
  status: EventReminderStatus
}

export interface EventAnnouncementRequest {
  subject: string
  message: string
  idempotency_key?: string
}

export interface EventAnnouncementResult {
  batch_id: string
  recipients: number
  queued: number
  skipped: number
}
