import { useQuery } from '@tanstack/react-query'

import type { User } from '@/lib/api/models/user'
import { queries } from '@/lib/api/queries'

// The extended /me fields from W1 (plan §3).
type AccessProfile = User & { is_superuser?: boolean; permissions?: string[] }

export interface AccessActor {
  id: string
  isSuperuser: boolean
  permissions: ReadonlySet<string>
  can: (permission: string) => boolean
}

/**
 * The signed-in admin as seen by the access pages. Only gates the view; every
 * mutation is checked again by the server.
 * shortcut: reads /me directly, switch to hooks/use-permission once W4 lands.
 */
export function useAccessActor() {
  const profile = useQuery(queries.auth.profile())
  const me = profile.data?.data as AccessProfile | undefined
  const isSuperuser = me?.is_superuser === true
  const permissions = new Set(me?.permissions ?? [])
  const actor: AccessActor = {
    id: me?.id ?? '',
    isSuperuser,
    permissions,
    can: (permission) => isSuperuser || permissions.has(permission),
  }
  return { actor, isPending: profile.isPending }
}
