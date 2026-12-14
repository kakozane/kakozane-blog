import { createBrowserRouter, redirect } from 'react-router'

import { currentUser, logout } from '../api/auth'
import { getPost } from '../api/content'
import { RequirePermission } from '../components/RequirePermission'
import { hasPermission, PERMISSIONS } from '../lib/permissions'
import LogoutError from '../pages/LogoutError'

export const router = createBrowserRouter([
  {
    path: '/',
    id: 'admin',
    loader: async () => {
      const user = await currentUser()
      return user ?? redirect('/login')
    },
    lazy: async () => ({ Component: (await import('../layout/AdminLayout')).default }),
    children: [
      { index: true, lazy: async () => ({ Component: (await import('../pages/Dashboard')).default }) },
      { path: 'posts', lazy: async () => { const Posts = (await import('../pages/Posts')).default; return { Component: () => <RequirePermission permission={PERMISSIONS.POSTS}><Posts /></RequirePermission> } } },
      { path: 'posts/new', loader: () => null, lazy: async () => { const Editor = (await import('../pages/PostEditor')).default; return { Component: () => <RequirePermission permission={PERMISSIONS.POSTS}><Editor /></RequirePermission> } } },
      {
        path: 'posts/:id/edit',
        loader: async ({ params }) => {
          const user = await currentUser()
          if (!user) return redirect('/login')
          if (!hasPermission(user, PERMISSIONS.POSTS)) return null
          return getPost(Number(params.id))
        },
        lazy: async () => { const Editor = (await import('../pages/PostEditor')).default; return { Component: () => <RequirePermission permission={PERMISSIONS.POSTS}><Editor /></RequirePermission> } },
      },
      { path: 'notes', loader: () => redirect('/posts') },
      { path: 'notes/new', loader: () => null, lazy: async () => { const Editor = (await import('../pages/PostEditor')).default; return { Component: () => <RequirePermission permission={PERMISSIONS.POSTS}><Editor kind="note" /></RequirePermission> } } },
      { path: 'notes/:id/edit', loader: ({ params }) => redirect(`/posts/${params.id}/edit`) },
      { path: 'trash', lazy: async () => { const Trash = (await import('../pages/Trash')).default; return { Component: () => <RequirePermission permission={PERMISSIONS.TRASH}><Trash /></RequirePermission> } } },
      { path: 'thinking', loader: () => redirect('/posts') },
      { path: 'pages', lazy: async () => { const Pages = (await import('../pages/Pages')).default; return { Component: () => <RequirePermission permission={PERMISSIONS.PAGES}><Pages /></RequirePermission> } } },
      { path: 'pages/new', lazy: async () => { const PageEditor = (await import('../pages/PageEditor')).default; return { Component: () => <RequirePermission permission={PERMISSIONS.PAGES}><PageEditor /></RequirePermission> } } },
      { path: 'pages/:id/edit', lazy: async () => { const PageEditor = (await import('../pages/PageEditor')).default; return { Component: () => <RequirePermission permission={PERMISSIONS.PAGES}><PageEditor /></RequirePermission> } } },
      { path: 'says', lazy: async () => { const Says = (await import('../pages/Says')).default; return { Component: () => <RequirePermission permission={[PERMISSIONS.POSTS, PERMISSIONS.SETTINGS]}><Says /></RequirePermission> } } },
      { path: 'categories', lazy: async () => { const Terms = (await import('../pages/Terms')).default; return { Component: () => <RequirePermission permission={PERMISSIONS.CATEGORIES}><Terms kind="categories" /></RequirePermission> } } },
      { path: 'tags', lazy: async () => { const Terms = (await import('../pages/Terms')).default; return { Component: () => <RequirePermission permission={PERMISSIONS.TAGS}><Terms kind="tags" /></RequirePermission> } } },
      { path: 'users', lazy: async () => { const Users = (await import('../pages/Users')).default; return { Component: () => <RequirePermission permission={PERMISSIONS.USERS}><Users /></RequirePermission> } } },
      { path: 'roles', lazy: async () => { const Roles = (await import('../pages/Roles')).default; return { Component: () => <RequirePermission permission={PERMISSIONS.ROLES}><Roles /></RequirePermission> } } },
      { path: 'profile', lazy: async () => ({ Component: (await import('../pages/Profile')).default }) },
      { path: 'visitor-card', lazy: async () => { const VisitorCard = (await import('../pages/VisitorCardConsole')).default; return { Component: () => <RequirePermission permission={PERMISSIONS.VISITOR_CARD}><VisitorCard /></RequirePermission> } } },
      { path: 'comments', lazy: async () => { const Comments = (await import('../pages/Comments')).default; return { Component: () => <RequirePermission permission={PERMISSIONS.COMMENTS}><Comments /></RequirePermission> } } },
      { path: 'media', lazy: async () => { const Media = (await import('../pages/Media')).default; return { Component: () => <RequirePermission permission={PERMISSIONS.MEDIA}><Media /></RequirePermission> } } },
      { path: 'friends', lazy: async () => { const Friends = (await import('../pages/Friends')).default; return { Component: () => <RequirePermission permission={PERMISSIONS.FRIENDS}><Friends /></RequirePermission> } } },
      { path: 'projects', lazy: async () => { const Projects = (await import('../pages/Projects')).default; return { Component: () => <RequirePermission permission={PERMISSIONS.PROJECTS}><Projects /></RequirePermission> } } },
      { path: 'monitor', lazy: async () => { const Monitor = (await import('../pages/Monitor')).default; return { Component: () => <RequirePermission permission={PERMISSIONS.MONITOR}><Monitor /></RequirePermission> } } },
      { path: 'monitor/login-logs', lazy: async () => { const Logs = (await import('../pages/MonitorLogs')).default; return { Component: () => <RequirePermission permission={PERMISSIONS.MONITOR_LOGIN_LOGS}><Logs kind="login" key="login" /></RequirePermission> } } },
      { path: 'monitor/operation-logs', lazy: async () => { const Logs = (await import('../pages/MonitorLogs')).default; return { Component: () => <RequirePermission permission={PERMISSIONS.MONITOR_OPERATION_LOGS}><Logs kind="operation" key="operation" /></RequirePermission> } } },
      { path: 'monitor/request-logs', lazy: async () => { const Logs = (await import('../pages/MonitorLogs')).default; return { Component: () => <RequirePermission permission={PERMISSIONS.MONITOR_REQUEST_LOGS}><Logs kind="request" key="request" /></RequirePermission> } } },
      { path: 'settings', lazy: async () => { const Settings = (await import('../pages/Settings')).default; return { Component: () => <RequirePermission permission={PERMISSIONS.SETTINGS}><Settings /></RequirePermission> } } },
    ],
  },
  { path: '/logout', loader: async () => {
    try { await logout(); return redirect('/login') }
    catch { return { error: '退出失败。' } }
  }, Component: LogoutError },
  { path: '/login', lazy: async () => ({ Component: (await import('../pages/Login')).default }) },
])
