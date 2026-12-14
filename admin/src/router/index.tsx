import { createBrowserRouter, redirect } from 'react-router'

import { getPost } from '../api/content'

import { currentUser, logout } from '../api/auth'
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
      { path: 'posts', lazy: async () => { const Posts = (await import('../pages/Posts')).default; return { Component: () => <Posts /> } } },
      { path: 'posts/new', loader: () => null, lazy: async () => { const Editor = (await import('../pages/PostEditor')).default; return { Component: () => <Editor /> } } },
      { path: 'posts/:id/edit', loader: ({ params }) => getPost(Number(params.id)), lazy: async () => { const Editor = (await import('../pages/PostEditor')).default; return { Component: () => <Editor /> } } },
      { path: 'notes', loader: () => redirect('/posts') },
      { path: 'notes/new', loader: () => null, lazy: async () => { const Editor = (await import('../pages/PostEditor')).default; return { Component: () => <Editor kind="note" /> } } },
      { path: 'notes/:id/edit', loader: ({ params }) => redirect(`/posts/${params.id}/edit`) },
      { path: 'trash', lazy: async () => ({ Component: (await import('../pages/Trash')).default }) },
      { path: 'thinking', loader: () => redirect('/posts') },
      { path: 'pages', lazy: async () => ({ Component: (await import('../pages/Pages')).default }) },
      { path: 'pages/new', lazy: async () => ({ Component: (await import('../pages/PageEditor')).default }) },
      { path: 'pages/:id/edit', lazy: async () => ({ Component: (await import('../pages/PageEditor')).default }) },
      { path: 'says', lazy: async () => ({ Component: (await import('../pages/Says')).default }) },
      { path: 'categories', lazy: async () => { const Terms = (await import('../pages/Terms')).default; return { Component: () => <Terms kind="categories" /> } } },
      { path: 'tags', lazy: async () => { const Terms = (await import('../pages/Terms')).default; return { Component: () => <Terms kind="tags" /> } } },
      { path: 'users', lazy: async () => ({ Component: (await import('../pages/Users')).default }) },
      { path: 'profile', lazy: async () => ({ Component: (await import('../pages/Profile')).default }) },
      { path: 'visitor-card', lazy: async () => ({ Component: (await import('../pages/VisitorCard')).default }) },
      { path: 'comments', lazy: async () => ({ Component: (await import('../pages/Comments')).default }) },
      { path: 'media', lazy: async () => ({ Component: (await import('../pages/Media')).default }) },
      { path: 'friends', lazy: async () => ({ Component: (await import('../pages/Friends')).default }) },
      { path: 'projects', lazy: async () => ({ Component: (await import('../pages/Projects')).default }) },
      { path: 'monitor', lazy: async () => ({ Component: (await import('../pages/Monitor')).default }) },
      { path: 'monitor/login-logs', lazy: async () => { const Logs = (await import('../pages/MonitorLogs')).default; return { Component: () => <Logs kind="login" key="login" /> } } },
      { path: 'monitor/operation-logs', lazy: async () => { const Logs = (await import('../pages/MonitorLogs')).default; return { Component: () => <Logs kind="operation" key="operation" /> } } },
      { path: 'monitor/request-logs', lazy: async () => { const Logs = (await import('../pages/MonitorLogs')).default; return { Component: () => <Logs kind="request" key="request" /> } } },
      { path: 'settings', lazy: async () => ({ Component: (await import('../pages/Settings')).default }) },
    ],
  },
  { path: '/logout', loader: async () => {
    try { await logout(); return redirect('/login') }
    catch { return { error: '退出失败。' } }
  }, Component: LogoutError },
  { path: '/login', lazy: async () => ({ Component: (await import('../pages/Login')).default }) },
])
