import type { ApiItemResponse } from '@/types/api'

import { api } from '../client-fetch'

export interface StorefrontPreviewSEO {
  title?: string
  description?: string
}

export interface StorefrontPreviewData {
  revision: number
  css: string
  seo: StorefrontPreviewSEO
}

export const storefrontPreviewService = {
  resolve: (token: string) =>
    api.post<ApiItemResponse<StorefrontPreviewData>>('/api/v1/storefront/preview', { token }),
}
