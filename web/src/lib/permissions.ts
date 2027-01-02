import type { User } from './api/models/user'
import { PERMISSIONS } from './constants/permissions.ts'

/** The access fields of GET /api/v1/me that gate the web views. */
export type UserAccess = Pick<User, 'is_superuser' | 'permissions'>
export type AdminUserAccess = UserAccess & { can_manage?: boolean }

export const STOREFRONT_PERMISSIONS = [
  PERMISSIONS.STOREFRONT_EDIT,
  PERMISSIONS.STOREFRONT_PUBLISH,
] as const

export const SETTINGS_MENU_PERMISSIONS = [
  PERMISSIONS.SETTINGS_MANAGE,
  ...STOREFRONT_PERMISSIONS,
] as const

export const STOREFRONT_ONLY_NAV_URLS = new Set(['/settings', '/'])

export type SettingsSections = {
  manageSettings: boolean
  storefrontEdit: boolean
  storefrontPublish: boolean
}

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

/** True when the user has storefront permission(s) without event management access. */
export function isStorefrontOnlyUser(user: AdminUserAccess | null | undefined): boolean {
  if (!user || user.is_superuser || user.can_manage) return false
  return hasAnyPermission(user, STOREFRONT_PERMISSIONS)
}

/** True when the user can enter the admin panel (event access or any storefront permission). */
export function canAccessAdmin(user: AdminUserAccess | null | undefined): boolean {
  if (!user) return false
  return Boolean(user.can_manage) || isStorefrontOnlyUser(user)
}

/** True when the Pengaturan sidebar item should be shown. */
export function canOpenSettingsMenu(user: UserAccess | null | undefined): boolean {
  return hasAnyPermission(user, SETTINGS_MENU_PERMISSIONS)
}

/** Destination for an authenticated user visiting an auth page (/admin or /sign-in). */
export function authenticatedRedirectPath(
  user: AdminUserAccess | null | undefined,
  admin: boolean,
): '/dashboard' | '/settings' | '/member' {
  if (!user) return '/member'
  if (user.is_superuser) return '/dashboard'
  if (admin && user.can_manage) return '/dashboard'
  if (admin && isStorefrontOnlyUser(user)) return '/settings'
  return '/member'
}

/**
 * Guard redirect for routes under /(app). Returns null when allowed.
 * Storefront-only accounts are restricted strictly to /settings.
 */
export function appRouteRedirectPath(
  user: AdminUserAccess | null | undefined,
  pathname: string,
): '/settings' | '/member' | null {
  if (!user) return '/member'
  if (user.is_superuser || user.can_manage) return null
  if (!isStorefrontOnlyUser(user)) return '/member'
  const normalized = pathname.replace(/\/+$/, '') || '/'
  if (normalized === '/settings') return null
  return '/settings'
}

/** Determines which sections /settings renders for the current user. */
export function settingsSectionsFor(user: UserAccess | null | undefined): SettingsSections {
  return {
    manageSettings: hasPermission(user, PERMISSIONS.SETTINGS_MANAGE),
    storefrontEdit: hasPermission(user, PERMISSIONS.STOREFRONT_EDIT),
    storefrontPublish: hasPermission(user, PERMISSIONS.STOREFRONT_PUBLISH),
  }
}
