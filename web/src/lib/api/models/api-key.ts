import type { ISO8601DateString } from '@/types/time'

/** One row of GET /api/v1/admin/api-keys. Raw keys are never returned here. */
export interface APIKey {
  id: string
  name: string
  key_prefix: string
  scopes: string[]
  last_used_at: ISO8601DateString | null
  expires_at: ISO8601DateString | null
  revoked_at: ISO8601DateString | null
  created_by: string | null
  created_by_name?: string | null
  created_at: ISO8601DateString
}

/** Response data of POST /api/v1/admin/api-keys; `key` is returned only once. */
export interface APIKeyCreated extends APIKey {
  key: string
}
