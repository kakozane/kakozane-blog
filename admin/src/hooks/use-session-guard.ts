import { useEffect, useRef } from 'react'
import { useNavigate, useRevalidator, useRouteLoaderData } from 'react-router'
import { currentUser } from '../api/auth'
import type { AdminUser } from '../types/auth'

function permissionSignature(user: AdminUser): string {
  return `${user.role}:${user.isSuperAdmin}:${user.displayName}:${[...user.permissions].sort().join(',')}`
}

// 接口鉴权会立即拒绝旧会话；轮询让停留中的页面也能及时退出或同步最新权限。
export function useSessionGuard() {
  const navigate = useNavigate()
  const revalidator = useRevalidator()
  const loaderUser = useRouteLoaderData('admin') as AdminUser | undefined
  const signatureRef = useRef(loaderUser ? permissionSignature(loaderUser) : '')
  signatureRef.current = loaderUser ? permissionSignature(loaderUser) : ''

  useEffect(() => {
    let disposed = false
    let pending = false
    async function check() {
      if (disposed || pending || document.hidden) return
      pending = true
      try {
        const user = await currentUser()
        if (disposed) return
        if (!user) {
          void navigate('/login', { replace: true, state: { sessionExpired: true } })
          return
        }
        const nextSignature = permissionSignature(user)
        if (signatureRef.current && nextSignature !== signatureRef.current) {
          revalidator.revalidate()
        }
      } catch { /* 网络故障不等于会话失效，等待下次检查。 */ }
      finally { pending = false }
    }
    void check()
    const timer = window.setInterval(check, 15_000)
    window.addEventListener('focus', check)
    document.addEventListener('visibilitychange', check)
    return () => {
      disposed = true
      window.clearInterval(timer)
      window.removeEventListener('focus', check)
      document.removeEventListener('visibilitychange', check)
    }
  }, [navigate, revalidator])
}
