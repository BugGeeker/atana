import axios from 'axios'

export const TOKEN_KEY = 'atana.token'

export const http = axios.create({
  baseURL: '/',
  timeout: 30_000,
  headers: {
    Accept: 'application/json',
  },
})

http.interceptors.request.use((config) => {
  const token = localStorage.getItem(TOKEN_KEY)
  if (token) config.headers.Authorization = `Bearer ${token}`
  return config
})

http.interceptors.response.use(
  (response) => response,
  (error) => {
    const message: string =
      error?.response?.data?.error || error?.message || '请求失败，请稍后重试'
    if (
      error?.response?.status === 401 &&
      !String(error?.config?.url ?? '').includes('/api/auth/login')
    ) {
      window.dispatchEvent(new CustomEvent('atana:unauthorized'))
    }
    return Promise.reject(new Error(message))
  },
)
