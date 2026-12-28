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

export interface RoleFormDto {
  key: string
  name: string
  description: string
  /** Role whose permissions the new role starts with. */
  copy_from?: string
}

export type RenameRoleDto = Pick<RoleFormDto, 'name' | 'description'>

export interface AccessAuditFilter {
  target?: string
  actor?: string
  cursor?: string
}
