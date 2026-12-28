import type { ApiItemResponse, ApiListResponse } from '@/types/api'

import { api } from '../client-fetch'
import type {
  EventSeriesFormDto,
  SeriesEventCompletionDto,
  SeriesMatrixParams,
  SeriesRecurrenceCommitDto,
  SeriesRecurrenceRequestDto,
} from '../dtos/series'
import type {
  EventSeries,
  EventSeriesItem,
  EventSeriesLink,
  IssueCertificatesResult,
  SeriesAttendanceSummary,
  SeriesCertificate,
  SeriesMaterialsResponse,
  SeriesMatrixResponse,
  SeriesRecurrenceCommitResult,
  SeriesRecurrencePreview,
} from '../models/series'

const base = '/api/v1/series'

export const seriesServices = {
  list: (params?: { search?: string; limit?: number; offset?: number }) =>
    api.get<ApiListResponse<EventSeries>>(base, { params }),
  eventLinks: () => api.get<ApiItemResponse<EventSeriesLink[]>>(`${base}/event-links`),
  get: (id: string) => api.get<ApiItemResponse<EventSeries>>(`${base}/${id}`),
  create: (body: EventSeriesFormDto) => api.post<ApiItemResponse<EventSeries>>(base, body),
  update: (id: string, body: EventSeriesFormDto) =>
    api.put<ApiItemResponse<EventSeries>>(`${base}/${id}`, body),
  delete: (id: string) => api.delete<ApiItemResponse<null>>(`${base}/${id}`),
  setEvents: (id: string, eventIds: string[], expectedUpdatedAt?: string) =>
    api.put<ApiItemResponse<EventSeriesItem[]>>(`${base}/${id}/events`, {
      event_ids: eventIds,
      ...(expectedUpdatedAt ? { expected_updated_at: expectedUpdatedAt } : {}),
    }),
  setEventCompletion: (id: string, eventId: string, body: SeriesEventCompletionDto) =>
    api.patch<ApiItemResponse<EventSeries>>(`${base}/${id}/events/${eventId}/completion`, body),
  previewRecurrences: (id: string, body: SeriesRecurrenceRequestDto) =>
    api.post<ApiItemResponse<SeriesRecurrencePreview>>(`${base}/${id}/recurrences/preview`, body),
  commitRecurrences: (id: string, body: SeriesRecurrenceCommitDto, idempotencyKey: string) =>
    api.post<ApiItemResponse<SeriesRecurrenceCommitResult>>(`${base}/${id}/recurrences`, body, {
      headers: { 'Idempotency-Key': idempotencyKey },
    }),
  matrix: (id: string, params?: SeriesMatrixParams) =>
    api.get<ApiItemResponse<SeriesMatrixResponse>>(`${base}/${id}/matrix`, { params }),
  materials: (id: string) =>
    api.get<ApiItemResponse<SeriesMaterialsResponse>>(`${base}/${id}/materials`),
  attendance: (id: string) =>
    api.get<ApiItemResponse<SeriesAttendanceSummary>>(`${base}/${id}/attendance`),
  listCertificates: (id: string) =>
    api.get<ApiItemResponse<SeriesCertificate[]>>(`${base}/${id}/certificates`),
  issueCertificates: (id: string) =>
    api.post<ApiItemResponse<IssueCertificatesResult>>(`${base}/${id}/certificates/issue`),
  certificatePdf: (seriesId: string, certificateId: string) =>
    api.get<Blob>(`${base}/${seriesId}/certificates/${certificateId}/pdf`, {
      responseType: 'blob',
    }),
  certificatePdfUrl: (seriesId: string, certificateId: string) =>
    `${base}/${seriesId}/certificates/${certificateId}/pdf`,
}
