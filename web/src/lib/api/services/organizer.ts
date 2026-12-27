import type { ApiItemResponse } from '@/types/api'
import { api } from '../client-fetch'

export interface Organizer {
  app_name: string
  name: string
  description: string
  contact: string
}

const path = '/api/v1/organizer'

export const organizer = {
  get: (signal: AbortSignal) => api.get<ApiItemResponse<Organizer | null>>(path, { signal }),
  save: (profile: Organizer) => api.put<ApiItemResponse<Organizer>>(path, profile),
}
