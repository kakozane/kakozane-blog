import { AppstoreOutlined, CommentOutlined, DashboardOutlined, FileTextOutlined, SettingOutlined, UserOutlined } from '@ant-design/icons'
import type { MenuDataItem } from '@ant-design/pro-components'

import { hasPermission, PERMISSIONS } from '../lib/permissions'
import type { AdminUser } from '../types/auth'

export type AdminMenuItem = MenuDataItem & {
  permission?: string
  children?: AdminMenuItem[]
}

export const adminMenu: AdminMenuItem[] = [
  { path: '/', name: '工作台', icon: <DashboardOutlined /> },
  { key: 'content', name: '内容管理', icon: <FileTextOutlined />, children: [
    { path: '/posts', name: '文章管理', permission: PERMISSIONS.POSTS },
    { path: '/pages', name: '自定义页面', permission: PERMISSIONS.PAGES },
    { path: '/trash', name: '回收站', permission: PERMISSIONS.TRASH },
    { path: '/categories', name: '分类管理', permission: PERMISSIONS.CATEGORIES },
    { path: '/tags', name: '标签管理', permission: PERMISSIONS.TAGS },
  ] },
  { key: 'community', name: '读者互动', icon: <CommentOutlined />, children: [
    { path: '/comments', name: '评论审核', permission: PERMISSIONS.COMMENTS },
    { path: '/users', name: '用户管理', permission: PERMISSIONS.USERS },
    { path: '/roles', name: '角色权限', permission: PERMISSIONS.ROLES },
    { path: '/visitor-card', name: '访客卡片', permission: PERMISSIONS.VISITOR_CARD },
  ] },
  { key: 'site', name: '站点管理', icon: <AppstoreOutlined />, children: [
    { path: '/media', name: '媒体库', permission: PERMISSIONS.MEDIA },
    { path: '/friends', name: '友情链接', permission: PERMISSIONS.FRIENDS },
    { path: '/projects', name: '项目管理', permission: PERMISSIONS.PROJECTS },
    { path: '/settings', name: '站点设置', icon: <SettingOutlined />, permission: PERMISSIONS.SETTINGS },
  ] },
  { key: 'monitor', name: '系统监控', icon: <DashboardOutlined />, children: [
    { path: '/monitor', name: '运行监控', permission: PERMISSIONS.MONITOR },
    { path: '/monitor/login-logs', name: '登录日志', permission: PERMISSIONS.MONITOR_LOGIN_LOGS },
    { path: '/monitor/operation-logs', name: '操作日志', permission: PERMISSIONS.MONITOR_OPERATION_LOGS },
    { path: '/monitor/request-logs', name: '异常与慢请求', permission: PERMISSIONS.MONITOR_REQUEST_LOGS },
  ] },
  { path: '/profile', name: '个人设置', icon: <UserOutlined /> },
]

export function filterAdminMenu(user: AdminUser): MenuDataItem[] {
  return adminMenu.flatMap((item): MenuDataItem[] => {
    if (item.children) {
      const children = item.children.filter(child => !child.permission || hasPermission(user, child.permission))
      if (children.length === 0) return []
      return [{ ...item, children }]
    }
    if (item.permission && !hasPermission(user, item.permission)) return []
    return [item]
  })
}

export function adminPageName(pathname: string): string {
  const items = adminMenu.flatMap(item => item.children ?? [item])
  return (items.find(item => item.path === pathname) ?? items.find(item => item.path !== '/' && pathname.startsWith(`${item.path}/`)))?.name ?? '管理后台'
}
