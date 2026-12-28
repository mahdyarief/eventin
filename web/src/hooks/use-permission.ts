import { useQuery } from '@tanstack/react-query'

import { queries } from '@/lib/api/queries'
import { hasAnyPermission, hasPermission } from '@/lib/permissions'

const NO_PERMISSIONS: string[] = []

/**
 * Permissions of the signed-in user from GET /api/v1/me. Use it to hide or
 * show views only; the API remains the authority. Denies while loading.
 */
export function usePermission() {
  const profile = useQuery(queries.auth.profile())
  const user = profile.data?.data
  return {
    userId: user?.id ?? '',
    permissions: user?.permissions ?? NO_PERMISSIONS,
    isSuperUser: user?.is_superuser ?? false,
    has: (permission: string) => hasPermission(user, permission),
    hasAny: (...permissions: string[]) => hasAnyPermission(user, permissions),
    isPending: profile.isPending,
  }
}
