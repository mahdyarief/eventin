import type { ApiItemResponse } from '@/types/api'
import { api } from '../client-fetch'
import type { EventMaterial, EventMaterialPayload } from '../models/material'

const eventsPath = '/api/v1/events'
const eventBySlug = (slug: string) => `${eventsPath}/${encodeURIComponent(slug)}`

function toRequestBody(payload: EventMaterialPayload): FormData | Record<string, unknown> {
  if (!payload.file) {
    return {
      title: payload.title,
      description: payload.description,
      material_type: payload.material_type,
      external_url: payload.external_url,
      sort_order: payload.sort_order,
      ...(payload.access_policy ? { access_policy: payload.access_policy } : {}),
    }
  }
  const form = new FormData()
  form.append('title', payload.title)
  form.append('description', payload.description)
  form.append('material_type', payload.material_type)
  if (payload.access_policy) {
    form.append('access_policy', payload.access_policy)
  }
  form.append('external_url', '')
  form.append('sort_order', String(payload.sort_order))
  form.append('file', payload.file)
  return form
}

export const eventMaterials = {
  listAdmin: (eventId: string) =>
    api.get<ApiItemResponse<EventMaterial[]>>(`${eventsPath}/${eventId}/materials`),
  create: ({ eventId, payload }: { eventId: string; payload: EventMaterialPayload }) =>
    api.post<ApiItemResponse<EventMaterial>>(
      `${eventsPath}/${eventId}/materials`,
      toRequestBody(payload),
    ),
  update: ({
    eventId,
    materialId,
    payload,
  }: {
    eventId: string
    materialId: string
    payload: EventMaterialPayload
  }) =>
    api.patch<ApiItemResponse<EventMaterial>>(
      `${eventsPath}/${eventId}/materials/${materialId}`,
      toRequestBody(payload),
    ),
  remove: ({ eventId, materialId }: { eventId: string; materialId: string }) =>
    api.delete<ApiItemResponse<{ id: string; deleted: boolean }>>(
      `${eventsPath}/${eventId}/materials/${materialId}`,
    ),
  downloadAdminFile: (eventId: string, materialId: string) =>
    api.get<Blob>(`${eventsPath}/${eventId}/materials/${materialId}/file`, {
      responseType: 'blob',
    }),
  listPublic: (slug: string, token: string) =>
    api.post<ApiItemResponse<EventMaterial[]>>(`${eventBySlug(slug)}/materials`, { token }),
  downloadPublicFile: (slug: string, materialId: string, token: string) =>
    api.post<Blob>(
      `${eventBySlug(slug)}/materials/${materialId}/file`,
      { token },
      { responseType: 'blob' },
    ),
}
