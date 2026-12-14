import type { PermissionGroup, Role, RoleInput, RoleUpdate } from '../types/role'

async function request<T>(path: string, options?: RequestInit): Promise<T> {
  const response = await fetch(path, {
    credentials: 'same-origin',
    ...options,
    headers: options?.body ? { 'Content-Type': 'application/json', ...options.headers } : options?.headers,
  })
  if (response.status === 204) return undefined as T
  const data = (await response.json()) as T & { error?: string }
  if (!response.ok) throw new Error(data.error ?? '请求失败')
  return data
}

export async function listPermissions(): Promise<PermissionGroup[]> {
  const data = await request<{ groups: PermissionGroup[] }>('/api/v1/admin/permissions')
  return data.groups
}

export async function listRoles(): Promise<Role[]> {
  const data = await request<{ items: Role[] }>('/api/v1/admin/roles')
  return data.items
}

export function createRole(input: RoleInput): Promise<Role> {
  return request<Role>('/api/v1/admin/roles', { method: 'POST', body: JSON.stringify(input) })
}

export function updateRole(id: number, input: RoleUpdate): Promise<Role> {
  return request<Role>(`/api/v1/admin/roles/${id}`, { method: 'PUT', body: JSON.stringify(input) })
}

export function deleteRole(id: number): Promise<void> {
  return request<void>(`/api/v1/admin/roles/${id}`, { method: 'DELETE' })
}
