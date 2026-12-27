import type { ApiItemResponse } from '@/types/api'

import { api } from '../client-fetch'
import type {
  Attendee,
  AttendeeBulkPayload,
  AttendeeBulkResult,
  AttendeeCreated,
  AttendeeImportSummary,
  AttendeePayload,
  AttendeeStatusFilter,
  DirectoryAttendeeDetail,
  DirectoryAttendeeList,
  IssuedTicket,
} from '../models/attendee'

const events = '/api/v1/events'
const directoryBase = '/api/v1/attendees'

function importFormData(file: File) {
  const form = new FormData()
  form.append('file', file)
  return form
}

export const attendeesApi = {
  list: (eventId: string, params: { q?: string; status?: AttendeeStatusFilter }) => {
    const query: Record<string, string> = {}
    const search = params.q?.trim()
    if (search) query.q = search
    if (params.status && params.status !== 'all') query.status = params.status
    return api.get<ApiItemResponse<Attendee[]>>(`${events}/${eventId}/attendees`, { params: query })
  },
  add: (eventId: string, body: AttendeePayload) =>
    api.post<ApiItemResponse<AttendeeCreated>>(`${events}/${eventId}/attendees`, body),
  update: (eventId: string, registrationId: string, body: AttendeePayload) =>
    api.patch<ApiItemResponse<Attendee>>(`${events}/${eventId}/attendees/${registrationId}`, body),
  revoke: (eventId: string, registrationId: string) =>
    api.post<ApiItemResponse<Attendee>>(`${events}/${eventId}/attendees/${registrationId}/revoke`),
  resend: (eventId: string, registrationId: string) =>
    api.post<ApiItemResponse<IssuedTicket>>(
      `${events}/${eventId}/attendees/${registrationId}/resend`,
    ),
  approve: (eventId: string, registrationId: string, note = '') =>
    api.post<ApiItemResponse<AttendeeCreated>>(
      `${events}/${eventId}/attendees/${registrationId}/approve`,
      { note },
    ),
  reject: (eventId: string, registrationId: string, note = '') =>
    api.post<ApiItemResponse<Attendee>>(`${events}/${eventId}/attendees/${registrationId}/reject`, {
      note,
    }),
  previewImport: (eventId: string, file: File) =>
    api.post<ApiItemResponse<AttendeeImportSummary>>(
      `${events}/${eventId}/attendees/import/preview`,
      importFormData(file),
    ),
  commitImport: (eventId: string, file: File) =>
    api.post<ApiItemResponse<AttendeeImportSummary>>(
      `${events}/${eventId}/attendees/import`,
      importFormData(file),
    ),
  bulk: (eventId: string, body: AttendeeBulkPayload) =>
    api.post<ApiItemResponse<AttendeeBulkResult>>(`${events}/${eventId}/attendees/bulk`, body),
  directory: (params: { q?: string; eventId?: string; limit?: number; offset?: number }) => {
    const query: Record<string, string | number> = {}
    const search = params.q?.trim()
    if (search) query.q = search
    if (params.eventId) query.event_id = params.eventId
    if (params.limit) query.limit = params.limit
    if (params.offset) query.offset = params.offset
    return api.get<ApiItemResponse<DirectoryAttendeeList>>(directoryBase, { params: query })
  },
  history: (email: string) =>
    api.get<ApiItemResponse<DirectoryAttendeeDetail>>(`${directoryBase}/history`, {
      params: { email },
    }),
}
