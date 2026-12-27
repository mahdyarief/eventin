import type { ApiItemResponse } from '@/types/api'
import { api } from '../client-fetch'
import type { WhatsAppTemplateRequest, WhatsAppTemplateView } from '../models/whatsapp'

const defaultPath = '/api/v1/whatsapp-template'

export const whatsappTemplateService = {
  getDefault: (signal?: AbortSignal) =>
    api.get<ApiItemResponse<WhatsAppTemplateView>>(defaultPath, { signal }),
  saveDefault: (body: WhatsAppTemplateRequest) =>
    api.put<ApiItemResponse<WhatsAppTemplateView>>(defaultPath, body),
  getEvent: (eventId: string, signal?: AbortSignal) =>
    api.get<ApiItemResponse<WhatsAppTemplateView>>(`/api/v1/events/${eventId}/whatsapp-template`, {
      signal,
    }),
  saveEvent: (eventId: string, body: WhatsAppTemplateRequest) =>
    api.put<ApiItemResponse<WhatsAppTemplateView>>(
      `/api/v1/events/${eventId}/whatsapp-template`,
      body,
    ),
}
