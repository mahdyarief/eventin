import type { User } from './api/models/user'
import { PERMISSIONS } from './constants/permissions.ts'

/** The access fields of GET /api/v1/me that gate the web views. */
export type UserAccess = Pick<User, 'is_superuser' | 'permissions'>

export const STOREFRONT_PERMISSIONS = [
  PERMISSIONS.STOREFRONT_EDIT,
  PERMISSIONS.STOREFRONT_PUBLISH,
] as const

export const SETTINGS_MENU_PERMISSIONS = [
  PERMISSIONS.SETTINGS_MANAGE,
  ...STOREFRONT_PERMISSIONS,
] as const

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

/** True when the user can enter the admin panel (event access or any storefront permission). */
export function canAccessAdmin(
  user: (UserAccess & { can_manage?: boolean }) | null | undefined,
): boolean {
  if (!user) return false
  return Boolean(user.can_manage) || hasAnyPermission(user, STOREFRONT_PERMISSIONS)
}

/** True when the Pengaturan sidebar item should be shown. */
export function canOpenSettingsMenu(user: UserAccess | null | undefined): boolean {
  return hasAnyPermission(user, SETTINGS_MENU_PERMISSIONS)
}
