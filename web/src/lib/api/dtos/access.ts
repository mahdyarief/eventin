import type { AccessUserStatus } from '../models/access'

export interface AccessUserFilter {
  q?: string
  role?: string
  status?: AccessUserStatus
  page?: number
}

/** PATCH /admin/users/:id changes the role, the status, or both. */
export interface UpdateAccessUserDto {
  role_id?: string
  disabled?: boolean
}

/** POST /admin/users creates a verified account with a temporary password. */
export interface CreateAccessUserDto {
  name: string
  email: string
  password: string
  role_id: string
}

export interface RoleFormDto {
  key: string
  name: string
  description: string
  /** Initial matrix, e.g. copied from another role; omitted means none. */
  permissions?: string[]
}

export type RenameRoleDto = Pick<RoleFormDto, 'name' | 'description'>

export interface AccessAuditFilter {
  target?: string
  actor?: string
  cursor?: string
}
