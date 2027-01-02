import type { ISO8601DateString } from '@/types/time'

export type APIKeyExpiryDto =
  | { expires_at: ISO8601DateString; never_expires?: never }
  | { never_expires: true; expires_at?: never }

/**
 * POST /api/v1/admin/api-keys creates an integration key.
 * Exactly one of `expires_at` or `never_expires: true` must be supplied.
 */
export type CreateAPIKeyDto = {
  name: string
  scopes: string[]
} & APIKeyExpiryDto
