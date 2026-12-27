import type { ApiItemResponse } from '@/types/api'
import { api } from '../client-fetch'
import type {
  EmailJob,
  EmailJobHistoryFilter,
  EmailJobHistoryPage,
  EmailJobStatus,
  EmailTemplatePreviewResponse,
  EmailTemplateRequest,
  EmailTemplateView,
  EventAnnouncementRequest,
  EventAnnouncementResult,
  EventReminderStatus,
  ReminderSyncResult,
} from '../models/email'

const defaultPath = '/api/v1/email-template'

export const emailService = {
  getDefaultTemplate: (signal?: AbortSignal) =>
    api.get<ApiItemResponse<EmailTemplateView>>(defaultPath, { signal }),
  saveDefaultTemplate: (body: EmailTemplateRequest) =>
    api.put<ApiItemResponse<EmailTemplateView>>(defaultPath, body),
  previewTemplate: (body: EmailTemplateRequest) =>
    api.post<ApiItemResponse<EmailTemplatePreviewResponse>>(`${defaultPath}/preview`, body),
  getEventTemplate: (eventId: string, signal?: AbortSignal) =>
    api.get<ApiItemResponse<EmailTemplateView>>(`/api/v1/events/${eventId}/email-template`, {
      signal,
    }),
  saveEventTemplate: (eventId: string, body: EmailTemplateRequest) =>
    api.put<ApiItemResponse<EmailTemplateView>>(`/api/v1/events/${eventId}/email-template`, body),
  listJobs: (status?: EmailJobStatus, signal?: AbortSignal) =>
    api.get<ApiItemResponse<EmailJob[]>>('/api/v1/email-jobs', {
      params: status ? { status } : undefined,
      signal,
    }),
  listHistory: (filter: EmailJobHistoryFilter, signal?: AbortSignal) =>
    api.get<ApiItemResponse<EmailJobHistoryPage>>('/api/v1/email-jobs/history', {
      params: {
        status: filter.status || undefined,
        kind: filter.kind || undefined,
        event_id: filter.event_id || undefined,
        q: filter.q?.trim() || undefined,
        limit: filter.limit,
        offset: filter.offset,
      },
      signal,
    }),
  retryJob: (jobId: string) =>
    api.post<ApiItemResponse<EmailJob>>(`/api/v1/email-jobs/${jobId}/retry`, {}),
  listEventJobs: (eventId: string, status?: EmailJobStatus, signal?: AbortSignal) =>
    api.get<ApiItemResponse<EmailJob[]>>(`/api/v1/events/${eventId}/email-jobs`, {
      params: status ? { status } : undefined,
      signal,
    }),
  retryEventJob: (eventId: string, jobId: string) =>
    api.post<ApiItemResponse<EmailJob>>(`/api/v1/events/${eventId}/email-jobs/${jobId}/retry`, {}),
  getEventReminders: (eventId: string, signal?: AbortSignal) =>
    api.get<ApiItemResponse<EventReminderStatus>>(`/api/v1/events/${eventId}/reminders`, {
      signal,
    }),
  syncEventReminders: (eventId: string) =>
    api.post<ApiItemResponse<ReminderSyncResult>>(`/api/v1/events/${eventId}/reminders/sync`, {}),
  sendEventAnnouncement: (eventId: string, body: EventAnnouncementRequest) =>
    api.post<ApiItemResponse<EventAnnouncementResult>>(
      `/api/v1/events/${eventId}/announcements`,
      body,
    ),
}
