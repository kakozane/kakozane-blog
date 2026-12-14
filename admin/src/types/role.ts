export interface PermissionItem {
  key: string
  name: string
  path: string
}

export interface PermissionGroup {
  key: string
  name: string
  items: PermissionItem[]
}

export interface Role {
  id: number
  code: string
  name: string
  description: string
  canAccessAdmin: boolean
  isSystem: boolean
  userCount: number
  permissions: string[]
  createdAt: string
  updatedAt: string
}

export interface RoleInput {
  code: string
  name: string
  description: string
  canAccessAdmin: boolean
  permissions: string[]
}

export interface RoleUpdate {
  name: string
  description: string
  canAccessAdmin: boolean
  permissions: string[]
}
