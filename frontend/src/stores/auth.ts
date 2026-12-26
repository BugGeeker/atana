import { computed, ref } from 'vue'
import { defineStore } from 'pinia'
import { authApi } from '../services/api'
import { TOKEN_KEY } from '../services/http'
import type { User } from '../types'

export const useAuthStore = defineStore('auth', () => {
  const token = ref(localStorage.getItem(TOKEN_KEY) ?? '')
  const user = ref<User | null>(null)
  const isAdmin = computed(() => user.value?.role === 'admin')

  function setSession(newToken: string, newUser: User) {
    token.value = newToken
    user.value = newUser
    localStorage.setItem(TOKEN_KEY, newToken)
  }

  async function login(username: string, password: string) {
    const result = await authApi.login({ username, password })
    setSession(result.token, result.user)
    return result.user
  }

  async function fetchMe() {
    if (!token.value) return null
    const me = await authApi.me()
    user.value = me
    return me
  }

  function logout() {
    token.value = ''
    user.value = null
    localStorage.removeItem(TOKEN_KEY)
  }

  return { token, user, isAdmin, setSession, login, fetchMe, logout }
})
