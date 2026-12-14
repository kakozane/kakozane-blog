import type { AdminUser } from '../types/auth'

export const PERMISSIONS = {
  POSTS: 'menu:posts',
  PAGES: 'menu:pages',
  TRASH: 'menu:trash',
  CATEGORIES: 'menu:categories',
  TAGS: 'menu:tags',
  COMMENTS: 'menu:comments',
  USERS: 'menu:users',
  ROLES: 'menu:roles',
  VISITOR_CARD: 'menu:visitor_card',
  MEDIA: 'menu:media',
  FRIENDS: 'menu:friends',
  PROJECTS: 'menu:projects',
  SETTINGS: 'menu:settings',
  MONITOR: 'menu:monitor',
  MONITOR_LOGIN_LOGS: 'menu:monitor_login_logs',
  MONITOR_OPERATION_LOGS: 'menu:monitor_operation_logs',
  MONITOR_REQUEST_LOGS: 'menu:monitor_request_logs',
} as const

export function hasPermission(user: AdminUser | null | undefined, ...required: string[]): boolean {
  if (!user) return false
  if (user.isSuperAdmin) return true
  if (required.length === 0) return true
  return required.some(key => user.permissions.includes(key))
}
