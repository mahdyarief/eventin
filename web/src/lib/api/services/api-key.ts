import type { ApiDeleteResponse, ApiItemResponse, ApiListResponse } from '@/types/api'

import type { CreateAPIKeyDto } from '../dtos/api-key'
import type { APIKey, APIKeyCreated } from '../models/api-key'

import { api } from '../client-fetch'

const base = '/api/v1/admin/api-keys'

const once = () => ({ headers: { 'X-Idempotency-Key': crypto.randomUUID() } })

export const apiKeyServices = {
  list: (signal?: AbortSignal) => api.get<ApiListResponse<APIKey>>(base, { signal }),
  // Deliberately omits X-Idempotency-Key so the one-time raw key is never cached server-side.
  create: (body: CreateAPIKeyDto) => api.post<ApiItemResponse<APIKeyCreated>>(base, body),
  revoke: (id: string) => api.delete<ApiDeleteResponse>(`${base}/${id}`, once()),
}
