import type { ApiDeleteResponse, ApiItemResponse, ApiListResponse } from '@/types/api'

import type {
  AccessAuditFilter,
  AccessUserFilter,
  RenameRoleDto,
  RoleFormDto,
  UpdateAccessUserDto,
} from '../dtos/access'
import type { AccessAuditPage, AccessRole, AccessUser, PermissionGroup } from '../models/access'

import { api } from '../client-fetch'

const base = '/api/v1/admin'

// Admin mutations run behind the Idempotency middleware; the axios replay after
// a token refresh reuses this config, so a retried write keeps its key.
const once = () => ({ headers: { 'X-Idempotency-Key': crypto.randomUUID() } })

export const accessServices = {
  users: (params: AccessUserFilter, signal?: AbortSignal) =>
    api.get<ApiListResponse<AccessUser>>(`${base}/users`, { params, signal }),
  updateUser: (id: string, body: UpdateAccessUserDto) =>
    api.patch<ApiItemResponse<AccessUser>>(`${base}/users/${id}`, body, once()),
  permissions: (signal?: AbortSignal) =>
    api.get<ApiItemResponse<PermissionGroup[]>>(`${base}/permissions`, { signal }),
  roles: (signal?: AbortSignal) =>
    api.get<ApiListResponse<AccessRole>>(`${base}/roles`, { signal }),
  role: (id: string, signal?: AbortSignal) =>
    api.get<ApiItemResponse<AccessRole>>(`${base}/roles/${id}`, { signal }),
  createRole: (body: RoleFormDto) =>
    api.post<ApiItemResponse<AccessRole>>(`${base}/roles`, body, once()),
  renameRole: (id: string, body: RenameRoleDto) =>
    api.patch<ApiItemResponse<AccessRole>>(`${base}/roles/${id}`, body, once()),
  deleteRole: (id: string) => api.delete<ApiDeleteResponse>(`${base}/roles/${id}`, once()),
  setRolePermissions: (id: string, permissions: string[]) =>
    api.put<ApiItemResponse<AccessRole>>(
      `${base}/roles/${id}/permissions`,
      { permissions },
      once(),
    ),
  audit: (params: AccessAuditFilter, signal?: AbortSignal) =>
    api.get<ApiItemResponse<AccessAuditPage>>(`${base}/access-audit`, { params, signal }),
}
