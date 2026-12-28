import type { User } from './api/models/user'

/** The access fields of GET /api/v1/me that gate the web views. */
export type UserAccess = Pick<User, 'is_superuser' | 'permissions'>

/**
 * True when the user holds the permission. Super users bypass the matrix.
 * Only gates what the UI shows; the API enforces the same rule.
 */
export function hasPermission(user: UserAccess | null | undefined, permission: string): boolean {
  if (!user) return false
  if (user.is_superuser) return true
  return (user.permissions ?? []).includes(permission)
}

/** True when the user holds at least one of the permissions. */
export function hasAnyPermission(
  user: UserAccess | null | undefined,
  permissions: readonly string[],
): boolean {
  return permissions.some((permission) => hasPermission(user, permission))
}
