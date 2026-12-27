import type { ApiItemResponse } from '@/types/api'
import { api } from '../client-fetch'
import type {
  EmailJob,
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
