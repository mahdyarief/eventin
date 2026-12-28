import type { AccessRole } from '@/lib/api/models/access'

import type { AccessActor } from './use-access-actor'

/** Roles the actor may hand out: never above their own permissions (plan §2.4). */
export function assignableRoles(roles: AccessRole[], actor: AccessActor) {
  if (actor.isSuperuser) return roles
  return roles.filter(
    (role) => !role.is_superuser && role.permissions.every((key) => actor.permissions.has(key)),
  )
}
