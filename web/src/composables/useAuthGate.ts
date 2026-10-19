import { useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import { useToastStore } from '../stores/toast'

// 登录守卫：用户相关操作（加购/询价等）调用前先校验登录态。
// 未登录则提示并跳登录页（带回跳地址），返回 false 表示已拦截。
export function useAuthGate() {
  const router = useRouter()
  const auth = useAuthStore()
  const toast = useToastStore()

  function requireLogin(message?: string, redirectTo?: string): boolean {
    if (auth.token) return true
    toast.show(message || '请先登录后再操作')
    router.push({
      name: 'login',
      query: redirectTo ? { redirect: redirectTo } : {},
    })
    return false
  }

  return { requireLogin }
}
