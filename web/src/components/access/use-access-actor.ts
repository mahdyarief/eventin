import { usePermission } from '@/hooks/use-permission'

export interface AccessActor {
  id: string
  isSuperuser: boolean
  permissions: ReadonlySet<string>
  can: (permission: string) => boolean
}

/**
 * The signed-in admin as seen by the access pages. Only gates the view; every
 * mutation is checked again by the server.
 */
export function useAccessActor() {
  const { userId, isSuperUser, permissions, has, isPending } = usePermission()
  const actor: AccessActor = {
    id: userId,
    isSuperuser: isSuperUser,
    permissions: new Set(permissions),
    can: has,
  }
  return { actor, isPending }
}
