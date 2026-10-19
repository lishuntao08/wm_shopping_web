export interface JwtPayload {
  userId?: number
  exp?: number
  [key: string]: unknown
}

// 仅解码 JWT payload（不校验签名），用于从登录返回的 token 中提取 userId。
export function decodeJWT(token: string): JwtPayload {
  try {
    const segment = token.split('.')[1]
    if (!segment) return {}
    const normalized = segment.replace(/-/g, '+').replace(/_/g, '/')
    const json = decodeURIComponent(
      atob(normalized)
        .split('')
        .map((c) => '%' + ('00' + c.charCodeAt(0).toString(16)).slice(-2))
        .join(''),
    )
    return JSON.parse(json) as JwtPayload
  } catch {
    return {}
  }
}
