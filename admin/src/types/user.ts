export type User = {
  id: number
  username: string
  displayName: string
  role: 'admin' | 'reader'
  roleId: number
  roleCode: string
  roleName: string
  status: 'active' | 'disabled'
  createdAt: string
  updatedAt: string
}

export type UserInput = { username: string; displayName: string; password: string; roleId: number }
export type UserUpdate = { displayName: string; roleId: number; status: User['status'] }
export type UserList = { items: User[]; total: number; page: number; pageSize: number }
