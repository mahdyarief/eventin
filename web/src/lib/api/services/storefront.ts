import type { ApiItemResponse } from '@/types/api'

import type { StorefrontRevisionsFilter, StorefrontRollbackDto } from '../dtos/storefront'
import type {
  StorefrontPreviewLink,
  StorefrontRevision,
  StorefrontRevisionsMeta,
  StorefrontView,
} from '../models/storefront'

import { api } from '../client-fetch'

type StorefrontRevisionsResponse = {
  message?: string
  data: StorefrontRevision[]
  metadata: StorefrontRevisionsMeta
}

const base = '/api/v1/storefront'

export const storefrontServices = {
  get: (revision: 'live' | 'draft' | number = 'live', signal?: AbortSignal) =>
    api.get<ApiItemResponse<StorefrontView>>(base, {
      params: { revision },
      signal,
    }),
  revisions: (params: StorefrontRevisionsFilter, signal?: AbortSignal) =>
    api.get<StorefrontRevisionsResponse>(`${base}/revisions`, {
      params,
      signal,
    }),
  rollback: (body: StorefrontRollbackDto) =>
    api.post<ApiItemResponse<StorefrontView>>(`${base}/rollback`, body),
  preview: (revision: number) =>
    api.post<ApiItemResponse<StorefrontPreviewLink>>(`${base}/revisions/${revision}/preview`),
}
