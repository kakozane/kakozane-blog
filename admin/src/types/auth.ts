export interface LoginInput {
  username: string
  password: string
}

export interface AdminUser {
  id: number
  username: string
  displayName: string
  role: string
  roleId: number
  roleName: string
  isSuperAdmin: boolean
  permissions: string[]
}

export interface AuthResponse {
  user: AdminUser
  error?: string
}
