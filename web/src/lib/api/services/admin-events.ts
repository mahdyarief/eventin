import type { ApiItemResponse } from '@/types/api'
import { api } from '../client-fetch'
import type {
  ManagedEvent,
  EventDraft,
  CheckInRequest,
  CheckInResult,
  CheckInCandidate,
  EventStaffAssignment,
  StaffAssignInput,
  ScanLogFilter,
  ScanLogList,
  CheckInAuditFilter,
  CheckInAuditList,
  CheckInCorrectionInput,
  DuplicateEventInput,
  CreateRecurrencesInput,
  EventConsumptionSummary,
  EventMonitor,
  EventReport,
  EventSession,
  EventSessionInput,
  MealRedemptionList,
  MealRedemptionRequest,
  MealRedemptionResult,
} from '../models/admin-event'
import type { EventFormField, EventFormFieldInput } from '../models/event-form'
import type { OfflineManifest } from '../models/offline-manifest'
import type { EventInvite, InviteCreateRequest, InviteCreateResult } from '../models/invite'
import type {
  EventVolunteer,
  EventVolunteerShift,
  VolunteerInput,
  VolunteerShiftInput,
} from '../models/volunteer'
import type { WaitlistAdvanceResult, WaitlistEntry } from '../models/waitlist'

const events = '/api/v1/events'

export const adminEvents = {
  list: () => api.get<ApiItemResponse<ManagedEvent[]>>('/api/v1/manage/events'),
  save: ({
    id,
    body,
    idempotencyKey,
  }: {
    id?: string
    body: EventDraft
    idempotencyKey?: string
  }) => {
    const config = idempotencyKey ? { headers: { 'X-Idempotency-Key': idempotencyKey } } : {}
    return id
      ? api.patch<ApiItemResponse<ManagedEvent>>(`${events}/${id}`, body, config)
      : api.post<ApiItemResponse<ManagedEvent>>(events, body, config)
  },
  uploadBanner: ({ id, file }: { id: string; file: File }) => {
    const form = new FormData()
    form.append('file', file)
    return api.post<ApiItemResponse<ManagedEvent>>(`${events}/${id}/banner`, form)
  },
  deleteBanner: (id: string) => api.delete<ApiItemResponse<ManagedEvent>>(`${events}/${id}/banner`),
  cancel: ({ id, reason }: { id: string; reason: string }) =>
    api.post<ApiItemResponse<ManagedEvent>>(`${events}/${id}/cancel`, { reason }),
  archive: (id: string) => api.post<ApiItemResponse<ManagedEvent>>(`${events}/${id}/archive`),
  duplicate: ({ id, body }: { id: string; body: DuplicateEventInput }) =>
    api.post<ApiItemResponse<ManagedEvent>>(`${events}/${id}/duplicate`, body),
  createRecurrences: ({ id, body }: { id: string; body: CreateRecurrencesInput }) =>
    api.post<ApiItemResponse<ManagedEvent[]>>(`${events}/${id}/recurrences`, body),
  remove: (id: string) =>
    api.delete<ApiItemResponse<{ id: string; deleted: boolean }>>(`${events}/${id}`),
  sessions: (id: string) => api.get<ApiItemResponse<EventSession[]>>(`${events}/${id}/sessions`),
  replaceSessions: ({ id, sessions }: { id: string; sessions: EventSessionInput[] }) =>
    api.put<ApiItemResponse<EventSession[]>>(`${events}/${id}/sessions`, { sessions }),
  createSession: ({ id, body }: { id: string; body: EventSessionInput }) =>
    api.post<ApiItemResponse<EventSession>>(`${events}/${id}/sessions`, body),
  updateSession: ({
    id,
    sessionId,
    body,
  }: {
    id: string
    sessionId: string
    body: EventSessionInput
  }) => api.patch<ApiItemResponse<EventSession>>(`${events}/${id}/sessions/${sessionId}`, body),
  deleteSession: ({ id, sessionId }: { id: string; sessionId: string }) =>
    api.delete<ApiItemResponse<{ id: string; deleted: boolean }>>(
      `${events}/${id}/sessions/${sessionId}`,
    ),
  formFields: (id: string) =>
    api.get<ApiItemResponse<EventFormField[]>>(`${events}/${id}/form-fields`),
  replaceFormFields: ({ id, fields }: { id: string; fields: EventFormFieldInput[] }) =>
    api.put<ApiItemResponse<EventFormField[]>>(`${events}/${id}/form-fields`, { fields }),
  listStaff: (id: string) =>
    api.get<ApiItemResponse<EventStaffAssignment[]>>(`${events}/${id}/staff`),
  assign: (id: string, body: StaffAssignInput) =>
    api.put<ApiItemResponse<EventStaffAssignment>>(`${events}/${id}/staff`, body),
  volunteers: (id: string) =>
    api.get<ApiItemResponse<EventVolunteer[]>>(`${events}/${id}/volunteers`),
  createVolunteer: ({ id, body }: { id: string; body: VolunteerInput }) =>
    api.post<ApiItemResponse<EventVolunteer>>(`${events}/${id}/volunteers`, body),
  updateVolunteer: ({
    id,
    volunteerId,
    body,
  }: {
    id: string
    volunteerId: string
    body: VolunteerInput
  }) =>
    api.patch<ApiItemResponse<EventVolunteer>>(`${events}/${id}/volunteers/${volunteerId}`, body),
  deleteVolunteer: ({ id, volunteerId }: { id: string; volunteerId: string }) =>
    api.delete<ApiItemResponse<{ id: string; deleted: boolean }>>(
      `${events}/${id}/volunteers/${volunteerId}`,
    ),
  volunteerShifts: (id: string) =>
    api.get<ApiItemResponse<EventVolunteerShift[]>>(`${events}/${id}/volunteer-shifts`),
  createVolunteerShift: ({ id, body }: { id: string; body: VolunteerShiftInput }) =>
    api.post<ApiItemResponse<EventVolunteerShift>>(`${events}/${id}/volunteer-shifts`, body),
  updateVolunteerShift: ({
    id,
    shiftId,
    body,
  }: {
    id: string
    shiftId: string
    body: VolunteerShiftInput
  }) =>
    api.patch<ApiItemResponse<EventVolunteerShift>>(
      `${events}/${id}/volunteer-shifts/${shiftId}`,
      body,
    ),
  deleteVolunteerShift: ({ id, shiftId }: { id: string; shiftId: string }) =>
    api.delete<ApiItemResponse<{ id: string; deleted: boolean }>>(
      `${events}/${id}/volunteer-shifts/${shiftId}`,
    ),
  scanLogs: (id: string, params: ScanLogFilter) =>
    api.get<ApiItemResponse<ScanLogList>>(`${events}/${id}/checkins/logs`, { params }),
  checkInAuditLogs: (id: string, params: CheckInAuditFilter) =>
    api.get<ApiItemResponse<CheckInAuditList>>(`${events}/${id}/checkins/audit`, { params }),
  checkOut: (
    id: string,
    body: {
      registration_id?: string
      code?: string
      token?: string
      gate?: string
      reason?: string
    },
  ) => api.post<ApiItemResponse<CheckInResult>>(`${events}/${id}/checkins/checkout`, body),
  correctCheckIn: (id: string, input: CheckInCorrectionInput) =>
    api.post<
      ApiItemResponse<{
        attendee: import('../models/attendee').Attendee
        audit: import('../models/admin-event').CheckInAuditLog
      }>
    >(`${events}/${id}/attendees/${input.registrationId}/checkin-correction`, {
      action: input.action,
      gate: input.gate,
      reason: input.reason,
    }),
  reports: (id: string) => api.get<ApiItemResponse<EventReport>>(`${events}/${id}/reports`),
  monitor: (id: string) => api.get<ApiItemResponse<EventMonitor>>(`${events}/${id}/monitor`),
  consumption: (id: string) =>
    api.get<ApiItemResponse<EventConsumptionSummary>>(`${events}/${id}/consumption`),
  mealRedemptions: (id: string, params?: { limit?: number; offset?: number }) =>
    api.get<ApiItemResponse<MealRedemptionList>>(`${events}/${id}/consumption/redemptions`, {
      params,
    }),
  redeemMeal: (id: string, request: MealRedemptionRequest) =>
    api.post<ApiItemResponse<MealRedemptionResult>>(
      `${events}/${id}/consumption/redeem`,
      { ...request.credential, note: request.note },
      {
        timeout: 12000,
        validateStatus: (status) => status === 201 || status === 200 || status === 409,
      },
    ),
  attendees: (id: string, format: 'csv' | 'xlsx' = 'csv') =>
    api.get<Blob>(`${events}/${id}/attendees.${format}`, { responseType: 'blob' }),
  ticketsPdf: (id: string) =>
    api.get<Blob>(`${events}/${id}/tickets.pdf`, { responseType: 'blob' }),
  ticketsQrZip: (id: string) =>
    api.get<Blob>(`${events}/${id}/tickets-qr.zip`, { responseType: 'blob' }),
  badgesPdf: (id: string) => api.get<Blob>(`${events}/${id}/badges.pdf`, { responseType: 'blob' }),
  attendeeTicketPdf: (id: string, registrationId: string) =>
    api.get<Blob>(`${events}/${id}/attendees/${registrationId}/ticket.pdf`, {
      responseType: 'blob',
    }),
  attendeeBadgePdf: (id: string, registrationId: string) =>
    api.get<Blob>(`${events}/${id}/attendees/${registrationId}/badge.pdf`, {
      responseType: 'blob',
    }),
  waitlist: (id: string) => api.get<ApiItemResponse<WaitlistEntry[]>>(`${events}/${id}/waitlist`),
  advanceWaitlist: (id: string) =>
    api.post<ApiItemResponse<WaitlistAdvanceResult>>(`${events}/${id}/waitlist/advance`),
  invites: (id: string) => api.get<ApiItemResponse<EventInvite[]>>(`${events}/${id}/invites`),
  createInvite: ({ id, body }: { id: string; body: InviteCreateRequest }) =>
    api.post<ApiItemResponse<InviteCreateResult>>(`${events}/${id}/invites`, body),
  revokeInvite: ({ id, inviteId }: { id: string; inviteId: string }) =>
    api.post<ApiItemResponse<EventInvite>>(`${events}/${id}/invites/${inviteId}/revoke`),
  searchCheckInAttendees: (id: string, q: string) =>
    api.get<ApiItemResponse<CheckInCandidate[]>>(`${events}/${id}/checkins/search`, {
      params: { q },
    }),
  offlineManifest: (id: string) =>
    api.get<ApiItemResponse<OfflineManifest>>(`${events}/${id}/offline-manifest`),
  checkIn: (id: string, request: CheckInRequest) =>
    api.post<ApiItemResponse<CheckInResult>>(
      `${events}/${id}/checkins`,
      { ...request.credential, gate: request.gate },
      {
        headers: { 'X-Idempotency-Key': request.requestId },
        timeout: 12000,
        validateStatus: (status) => status === 201 || status === 200 || status === 409,
      },
    ),
}
