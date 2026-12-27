import type { ApiItemResponse, ApiListResponse } from '@/types/api'

import { api } from '../client-fetch'
import type { EventSeriesFormDto } from '../dtos/series'
import type {
  EventSeries,
  EventSeriesItem,
  SeriesAttendanceSummary,
  SeriesCertificate,
} from '../models/series'

const base = '/api/v1/series'

export const seriesServices = {
  list: (params?: { search?: string; limit?: number; offset?: number }) =>
    api.get<ApiListResponse<EventSeries>>(base, { params }),
  get: (id: string) => api.get<ApiItemResponse<EventSeries>>(`${base}/${id}`),
  create: (body: EventSeriesFormDto) => api.post<ApiItemResponse<EventSeries>>(base, body),
  update: (id: string, body: EventSeriesFormDto) =>
    api.put<ApiItemResponse<EventSeries>>(`${base}/${id}`, body),
  delete: (id: string) => api.delete<ApiItemResponse<null>>(`${base}/${id}`),
  setEvents: (id: string, eventIds: string[]) =>
    api.put<ApiItemResponse<EventSeriesItem[]>>(`${base}/${id}/events`, {
      event_ids: eventIds,
    }),
  attendance: (id: string) =>
    api.get<ApiItemResponse<SeriesAttendanceSummary>>(`${base}/${id}/attendance`),
  listCertificates: (id: string) =>
    api.get<ApiItemResponse<SeriesCertificate[]>>(`${base}/${id}/certificates`),
  issueCertificates: (id: string) =>
    api.post<ApiItemResponse<SeriesCertificate[]>>(`${base}/${id}/certificates/issue`),
  certificatePdfUrl: (seriesId: string, certificateId: string) =>
    `${base}/${seriesId}/certificates/${certificateId}/pdf`,
}
