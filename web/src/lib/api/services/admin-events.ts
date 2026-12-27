import type { ApiItemResponse } from '@/types/api'
import { api } from '../client-fetch'
import type {
  ManagedEvent,
  EventDraft,
  EventRole,
  CheckInRequest,
  CheckInResult,
} from '../models/admin-event'

const events = '/api/v1/events'

export const adminEvents = {
  list: () => api.get<ApiItemResponse<ManagedEvent[]>>('/api/v1/manage/events'),
  save: ({ id, body }: { id?: string; body: EventDraft }) =>
    id
      ? api.patch<ApiItemResponse<ManagedEvent>>(`${events}/${id}`, body)
      : api.post<ApiItemResponse<ManagedEvent>>(events, body),
  cancel: ({ id, reason }: { id: string; reason: string }) =>
    api.post<ApiItemResponse<ManagedEvent>>(`${events}/${id}/cancel`, { reason }),
  archive: (id: string) => api.post<ApiItemResponse<ManagedEvent>>(`${events}/${id}/archive`),
  remove: (id: string) =>
    api.delete<ApiItemResponse<{ id: string; deleted: boolean }>>(`${events}/${id}`),
  assign: (id: string, body: { email: string; role: EventRole }) =>
    api.put(`${events}/${id}/staff`, body),
  attendees: (id: string, format: 'csv' | 'xlsx' = 'csv') =>
    api.get<Blob>(`${events}/${id}/attendees.${format}`, { responseType: 'blob' }),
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
