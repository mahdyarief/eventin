import { infiniteQueryOptions, mutationOptions, queryOptions } from '@tanstack/react-query'

import { getQueryClient } from '@/lib/providers/react-query'

import type { AccessAuditPage } from '../models/access'
import type {
  AccessAuditFilter,
  AccessUserFilter,
  CreateAccessUserDto,
  RenameRoleDto,
  RoleFormDto,
  UpdateAccessUserDto,
} from '../dtos/access'

import { accessServices } from '../services/access'

const ACCESS_KEY = 'admin-access'

export const accessKeys = {
  all: [ACCESS_KEY] as const,
  users: (filter: AccessUserFilter) => [ACCESS_KEY, 'users', filter] as const,
  permissions: [ACCESS_KEY, 'permissions'] as const,
  roles: [ACCESS_KEY, 'roles'] as const,
  role: (id: string) => [ACCESS_KEY, 'roles', id] as const,
  audit: (filter: AccessAuditFilter) => [ACCESS_KEY, 'audit', filter] as const,
}

// Every access mutation can change user counts, role lists and the audit log,
// so one invalidation of the whole feature keeps the tabs consistent.
const invalidateAccess = () => getQueryClient().invalidateQueries({ queryKey: accessKeys.all })

export const accessQueries = {
  users: (filter: AccessUserFilter) =>
    queryOptions({
      queryKey: accessKeys.users(filter),
      queryFn: async ({ signal }) => (await accessServices.users(filter, signal)).data,
      placeholderData: (previous) => previous,
    }),
  permissions: queryOptions({
    queryKey: accessKeys.permissions,
    queryFn: async ({ signal }) => (await accessServices.permissions(signal)).data.data,
    staleTime: Infinity, // The catalog only changes with a deploy.
  }),
  roles: queryOptions({
    queryKey: accessKeys.roles,
    queryFn: async ({ signal }) => (await accessServices.roles(signal)).data.data,
  }),
  role: (id: string) =>
    queryOptions({
      queryKey: accessKeys.role(id),
      queryFn: async ({ signal }) => (await accessServices.role(id, signal)).data.data,
    }),
  audit: (filter: Omit<AccessAuditFilter, 'cursor'>) =>
    infiniteQueryOptions({
      queryKey: accessKeys.audit(filter),
      queryFn: async ({ pageParam, signal }): Promise<AccessAuditPage> => {
        const { data } = await accessServices.audit(
          { ...filter, cursor: pageParam || undefined },
          signal,
        )
        return { items: data.data, next_cursor: data.metadata.next_cursor }
      },
      initialPageParam: '',
      getNextPageParam: (page) => page.next_cursor || undefined,
    }),

  createUser: mutationOptions({
    mutationFn: async (body: CreateAccessUserDto) =>
      (await accessServices.createUser(body)).data.data,
    onSuccess: invalidateAccess,
  }),
  updateUser: mutationOptions({
    mutationFn: async ({ id, ...body }: UpdateAccessUserDto & { id: string }) =>
      (await accessServices.updateUser(id, body)).data,
    onSuccess: invalidateAccess,
  }),
  createRole: mutationOptions({
    mutationFn: async (body: RoleFormDto) => (await accessServices.createRole(body)).data.data,
    onSuccess: invalidateAccess,
  }),
  renameRole: mutationOptions({
    mutationFn: async ({ id, ...body }: RenameRoleDto & { id: string }) =>
      (await accessServices.renameRole(id, body)).data.data,
    onSuccess: invalidateAccess,
  }),
  deleteRole: mutationOptions({
    mutationFn: async (id: string) => (await accessServices.deleteRole(id)).data,
    onSuccess: invalidateAccess,
  }),
  setRolePermissions: mutationOptions({
    mutationFn: async ({ id, permissions }: { id: string; permissions: string[] }) =>
      (await accessServices.setRolePermissions(id, permissions)).data.data,
    onSuccess: invalidateAccess,
  }),
}
