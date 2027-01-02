import type { ApiItemResponse } from '@/types/api'

import type {
  StorefrontPreviewData,
  StorefrontPreviewSEO,
  StorefrontPreviewState,
} from '../../storefront-preview'
import { api } from '../client-fetch'

export type { StorefrontPreviewData, StorefrontPreviewSEO, StorefrontPreviewState }

export const storefrontPreviewService = {
  resolve: (token: string) =>
    api.post<ApiItemResponse<StorefrontPreviewData>>('/api/v1/storefront/preview', { token }),
}
