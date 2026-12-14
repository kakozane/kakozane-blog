import { CommentOutlined, EditOutlined, IdcardOutlined, PictureOutlined, SafetyCertificateOutlined, SettingOutlined, UserOutlined } from '@ant-design/icons'
import { Button, Card, Empty, Statistic, Table, Tag, Typography, message } from 'antd'
import { useEffect, useState } from 'react'
import { Link, useRouteLoaderData } from 'react-router'

import { listComments } from '../api/comments'
import { listPosts } from '../api/content'
import { listUsers } from '../api/users'
import { hasPermission, PERMISSIONS } from '../lib/permissions'
import type { AdminUser } from '../types/auth'
import type { Post } from '../types/content'

type Counts = { posts?: number; drafts?: number; users?: number; pending?: number }

export default function Dashboard() {
  const user = useRouteLoaderData('admin') as AdminUser
  const canPosts = hasPermission(user, PERMISSIONS.POSTS)
  const canUsers = hasPermission(user, PERMISSIONS.USERS)
  const canComments = hasPermission(user, PERMISSIONS.COMMENTS)
  const canRoles = hasPermission(user, PERMISSIONS.ROLES)
  const canVisitorCard = hasPermission(user, PERMISSIONS.VISITOR_CARD)
  const canMedia = hasPermission(user, PERMISSIONS.MEDIA)
  const canSettings = hasPermission(user, PERMISSIONS.SETTINGS)

  const [counts, setCounts] = useState<Counts | null>(null)
  const [latest, setLatest] = useState<Post[]>([])

  useEffect(() => {
    let active = true
    async function load() {
      const nextCounts: Counts = {}
      const tasks: Promise<void>[] = []
      if (canPosts) {
        tasks.push(
          listPosts(1, 5).then(res => {
            nextCounts.posts = res.total
            if (active) setLatest(res.items)
          }),
          listPosts(1, 1, 'draft').then(res => { nextCounts.drafts = res.total }),
        )
      }
      if (canUsers) {
        tasks.push(listUsers().then(res => { nextCounts.users = res.total }))
      }
      if (canComments) {
        tasks.push(listComments(1, 'pending').then(res => { nextCounts.pending = res.total }))
      }
      if (tasks.length === 0) {
        if (active) setCounts({})
        return
      }
      try {
        await Promise.all(tasks)
        if (active) setCounts(nextCounts)
      } catch (cause) {
        if (active) {
          setCounts({})
          message.error(cause instanceof Error ? cause.message : '概览加载失败')
        }
      }
    }
    void load()
    return () => { active = false }
  }, [canPosts, canUsers, canComments])

  const quickLinks = [
    canPosts && { to: '/posts/new', icon: <EditOutlined />, label: '写文章' },
    canComments && { to: '/comments', icon: <CommentOutlined />, label: '审核评论' },
    canUsers && { to: '/users', icon: <UserOutlined />, label: '用户管理' },
    canRoles && { to: '/roles', icon: <SafetyCertificateOutlined />, label: '角色权限' },
    canVisitorCard && { to: '/visitor-card', icon: <IdcardOutlined />, label: '访客卡片' },
    canMedia && { to: '/media', icon: <PictureOutlined />, label: '媒体库' },
    canSettings && { to: '/settings', icon: <SettingOutlined />, label: '站点设置' },
  ].filter(Boolean) as Array<{ to: string; icon: React.ReactNode; label: string }>

  return (
    <section className="admin-page">
      <div className="admin-page-heading">
        <div>
          <Typography.Title level={2}>工作台</Typography.Title>
          <Typography.Text type="secondary">欢迎回来，{user.displayName}（{user.roleName}）。从这里开始管理你的博客。</Typography.Text>
        </div>
        {canPosts && <Link to="/posts/new"><Button type="primary" icon={<EditOutlined />}>写文章</Button></Link>}
      </div>

      {(canPosts || canUsers || canComments) && (
        <div className="dashboard-grid">
          {canPosts && <Card><Statistic title="全部文章" value={counts?.posts ?? '—'} /><Link to="/posts">管理文章 →</Link></Card>}
          {canPosts && <Card><Statistic title="草稿" value={counts?.drafts ?? '—'} /><Link to="/posts">继续写作 →</Link></Card>}
          {canUsers && <Card><Statistic title="用户" value={counts?.users ?? '—'} /><Link to="/users">管理用户 →</Link></Card>}
          {canComments && <Card><Statistic title="待审核评论" value={counts?.pending ?? '—'} /><Link to="/comments">处理评论 →</Link></Card>}
        </div>
      )}

      <div className="dashboard-sections">
        {canPosts ? (
          <Card className="dashboard-latest" title="近期文章" extra={<Link to="/posts">全部文章</Link>}>
            <Table<Post> size="small" rowKey="id" loading={!counts} dataSource={latest} pagination={false} columns={[
              { title: '标题', dataIndex: 'title', render: (_, post) => <Link to={`/posts/${post.id}/edit`}>{post.title}</Link> },
              { title: '状态', dataIndex: 'status', width: 90, render: (value: string) => <Tag color={value === 'published' ? 'green' : 'default'}>{value === 'published' ? '已发布' : '草稿'}</Tag> },
              { title: '更新日期', dataIndex: 'updatedAt', width: 110, render: (value: string) => new Date(value).toLocaleDateString('zh-CN') },
            ]} />
          </Card>
        ) : (
          <Card title="当前权限范围">
            <Empty description={quickLinks.length > 0 ? '请从左侧菜单或右侧快捷入口进入已授权功能' : '当前角色暂无业务菜单权限，如需开通请联系超级管理员'} />
          </Card>
        )}
        <Card title="快捷入口">
          {quickLinks.length > 0 ? (
            <div className="dashboard-quick-links">
              {quickLinks.map(item => <Link key={item.to} to={item.to}>{item.icon}{item.label}</Link>)}
            </div>
          ) : (
            <div className="dashboard-quick-links">
              <Link to="/profile"><UserOutlined />个人设置</Link>
            </div>
          )}
        </Card>
      </div>
    </section>
  )
}
