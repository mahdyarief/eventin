import { axiosErrorMessage } from '@/lib/api/axios-error'
import type { PublicSeriesMeeting } from '@/lib/api/models/portal-series'
import { registerSeriesFamilyMeeting, registerSeriesMeeting } from '@/lib/api/queries/portal-series'
import type { FamilyTicketBatch, PublicEvent, Ticket } from '@/lib/api/queries/public-events'
import { collectVisibleAnswers } from '@/lib/form-rules'

import type { MeetingFormDraft } from './BulkRegisterMeetingFields'
import type { FamilyMemberDraft } from './FamilyMembersField'

export type BulkResultStatus = 'ticket' | 'pending_approval' | 'full' | 'timeout' | 'failed'

export interface BulkMeetingResult {
  meeting: PublicSeriesMeeting
  status: BulkResultStatus
  message?: string
  ticket?: Ticket
  familyBatch?: FamilyTicketBatch
}

export const EMPTY_MEETING_DRAFT: MeetingFormDraft = { session_id: '', area: '', answers: {} }

export function makeBulkIdempotencyKey(): string {
  if (typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function') {
    return crypto.randomUUID()
  }
  return 'xxxxxxxx-xxxx-4xxx-yxxx-xxxxxxxxxxxx'.replace(/[xy]/g, (ch) => {
    const rand = (Math.random() * 16) | 0
    const value = ch === 'x' ? rand : (rand & 0x3) | 0x8
    return value.toString(16)
  })
}

export function isLockedBulkStatus(status: BulkResultStatus): boolean {
  return status === 'ticket' || status === 'pending_approval'
}

export function classifyBulkRegisterError(error: unknown): {
  status: BulkResultStatus
  message: string
} {
  const err = error as {
    code?: string
    request?: unknown
    response?: { status?: number }
  } | null
  const code = err?.code
  const httpStatus = err?.response?.status
  const message = axiosErrorMessage(error)
  const isNetworkUnknown = Boolean(err?.request && !err?.response)
  const isGatewayUnknown = httpStatus === 502 || httpStatus === 503 || httpStatus === 504
  if (
    code === 'ECONNABORTED' ||
    code === 'ETIMEDOUT' ||
    /timeout/i.test(message) ||
    isNetworkUnknown ||
    isGatewayUnknown
  ) {
    return {
      status: 'timeout',
      message: 'Hasil belum diketahui. Periksa Tiket saya atau email sebelum mencoba lagi.',
    }
  }
  if (httpStatus === 409 && /penuh|full|kuota/i.test(message)) {
    return { status: 'full', message }
  }
  return { status: 'failed', message }
}

interface SubmitBulkMeetingInput {
  meeting: PublicSeriesMeeting
  event: PublicEvent | undefined
  draft: MeetingFormDraft
  mode: 'individual' | 'family'
  name: string
  email: string
  phone: string
  familyMembers: FamilyMemberDraft[]
  idempotencyKey: string
}

export async function submitBulkMeeting(input: SubmitBulkMeetingInput): Promise<BulkMeetingResult> {
  const { meeting, event, draft, mode, name, email, phone, familyMembers, idempotencyKey } = input
  if (!event) {
    return {
      meeting,
      status: 'failed',
      message: 'Detail pertemuan belum tervalidasi atau gagal dimuat.',
    }
  }
  const fields = event.form_fields ?? []
  const answers = fields.length > 0 ? collectVisibleAnswers(fields, draft.answers) : undefined
  const hasAreaQuota = Boolean(event.enable_area_quota)
  const trimmedName = name.trim()
  const trimmedEmail = email.trim()
  const trimmedPhone = phone.trim() || undefined

  try {
    if (mode === 'family') {
      const memberItems = [
        { name: trimmedName, area: hasAreaQuota ? draft.area || undefined : undefined },
        ...familyMembers.map((m) => ({
          name: m.name.trim(),
          area: hasAreaQuota ? m.area || undefined : undefined,
        })),
      ]
      const batch = await registerSeriesFamilyMeeting(
        meeting.slug,
        {
          email: trimmedEmail,
          phone: trimmedPhone,
          members: memberItems.map((m) => m.name),
          member_items: hasAreaQuota ? memberItems : undefined,
          session_id: draft.session_id || undefined,
          area: hasAreaQuota ? draft.area || undefined : undefined,
          answers,
        },
        idempotencyKey,
      )
      return {
        meeting,
        status: batch.pending_approval ? 'pending_approval' : 'ticket',
        message: batch.pending_approval
          ? 'Menunggu persetujuan panitia.'
          : `${batch.tickets.length} tiket keluarga diterbitkan.`,
        familyBatch: batch,
      }
    }

    const ticket = await registerSeriesMeeting(
      meeting.slug,
      {
        name: trimmedName,
        email: trimmedEmail,
        phone: trimmedPhone,
        session_id: draft.session_id || undefined,
        area: hasAreaQuota ? draft.area || undefined : undefined,
        answers,
      },
      idempotencyKey,
    )
    const pending = ticket.pending_approval || ticket.approval_status === 'pending'
    return {
      meeting,
      status: pending ? 'pending_approval' : 'ticket',
      message: pending ? 'Menunggu persetujuan panitia.' : 'Tiket berhasil diterbitkan.',
      ticket,
    }
  } catch (error) {
    const classified = classifyBulkRegisterError(error)
    return { meeting, status: classified.status, message: classified.message }
  }
}
