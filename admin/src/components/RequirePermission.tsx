import { Button, Result } from 'antd'
import type { ReactNode } from 'react'
import { Link, useRouteLoaderData } from 'react-router'

import { hasPermission } from '../lib/permissions'
import type { AdminUser } from '../types/auth'

export function Forbidden() {
  return (
    <Result
      status="403"
      title="无权访问"
      subTitle="当前角色未配置该菜单权限，请联系超级管理员在「角色权限」中授权。"
      extra={<Link to="/"><Button type="primary">返回工作台</Button></Link>}
    />
  )
}

export function RequirePermission({ permission, children }: { permission: string | string[]; children: ReactNode }) {
  const user = useRouteLoaderData('admin') as AdminUser | undefined
  const required = Array.isArray(permission) ? permission : [permission]
  if (!hasPermission(user, ...required)) return <Forbidden />
  return <>{children}</>
}
