import { defineStore } from 'pinia'
import { ref } from 'vue'
import { login as apiLogin, register as apiRegister, getUser } from '../api/user'
import { decodeJWT } from '../utils/jwt'
import type { LoginRequest, RegisterRequest } from '../types/user'

const TOKEN_KEY = 'user_token'
const NAME_KEY = 'user_name'
const EMAIL_KEY = 'user_email'
const ROLE_KEY = 'user_role'

export const useAuthStore = defineStore('auth', () => {
  const token = ref<string>(localStorage.getItem(TOKEN_KEY) || '')
  const username = ref<string>(localStorage.getItem(NAME_KEY) || '')
  const email = ref<string>(localStorage.getItem(EMAIL_KEY) || '')
  const role = ref<string>(localStorage.getItem(ROLE_KEY) || '')

  function isAdmin() {
    return role.value === 'admin'
  }

  async function login(req: LoginRequest) {
    const resp = await apiLogin(req)
    token.value = resp.token
    localStorage.setItem(TOKEN_KEY, resp.token)

    const payload = decodeJWT(resp.token)
    role.value = (payload.role as string) || ''
    localStorage.setItem(ROLE_KEY, role.value)

    const uid = payload.userId
    if (uid) {
      try {
        const u = await getUser(uid)
        username.value = u.name
        email.value = u.email
        localStorage.setItem(NAME_KEY, u.name)
        localStorage.setItem(EMAIL_KEY, u.email)
      } catch {
        username.value = req.email
        localStorage.setItem(NAME_KEY, req.email)
      }
    } else {
      username.value = req.email
      localStorage.setItem(NAME_KEY, req.email)
    }
  }

  async function register(req: RegisterRequest) {
    await apiRegister(req)
  }

  function logout() {
    token.value = ''
    username.value = ''
    email.value = ''
    role.value = ''
    localStorage.removeItem(TOKEN_KEY)
    localStorage.removeItem(NAME_KEY)
    localStorage.removeItem(EMAIL_KEY)
    localStorage.removeItem(ROLE_KEY)
    window.location.href = '/login'
  }

  return { token, username, email, role, isAdmin, login, register, logout }
})
