import type { ISO8601DateString } from '@/types/time'

/**
 * Admin access contract (plan §3, /api/v1/admin/*). Mirrors the W3 handlers;
 * the server stays the authority, these types only shape the UI.
 */

export type AccessUserStatus = 'active' | 'disabled'

/** `metadata` of GET /admin/users: the page is 1-based and fixed in size. */
export interface AccessUserMeta {
  total: number
  page: number
  per_page: number
}

/** One row of GET /admin/users. */
export interface AccessUser {
  id: string
  name: string
  email: string
  image: string | null
  role_id: string
  role_key: string
  role_name: string
  disabled_at: ISO8601DateString | null
  event_assignments: number
}

/** One permission of the catalog (server/internal/lib/permission/catalog.go). */
export interface Permission {
  key: string
  module: string
  label: string
  description: string
}

/** GET /admin/permissions groups the catalog by module. */
export interface PermissionGroup {
  module: string
  permissions: Permission[]
}

export interface AccessRole {
  id: string
  key: string
  name: string
  description: string
  is_system: boolean
  is_superuser: boolean
  user_count: number
  permissions: string[]
  created_at: ISO8601DateString
  updated_at: ISO8601DateString
}

/** One row of GET /admin/access-audit. */
export interface AccessAuditLog {
  id: string
  actor_id: string | null
  actor_name: string | null
  api_key_id?: string | null
  api_key_name?: string | null
  action: string
  target_type: string
  target_id: string
  target_label: string | null
  before: unknown
  after: unknown
  request_id: string
  created_at: ISO8601DateString
}

/** `metadata` of GET /admin/access-audit: `next_cursor` is empty on the last page. */
export interface AccessAuditMeta {
  limit: number
  next_cursor: string
}

/** One keyset page of the audit log, as the audit tab consumes it. */
export interface AccessAuditPage {
  items: AccessAuditLog[]
  next_cursor: string
}
