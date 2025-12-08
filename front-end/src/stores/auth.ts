import { ref, computed } from 'vue'
import { defineStore } from 'pinia'

interface AuthState {
  accessToken: string | null
  refreshToken: string | null
  userId: number | null
  expiresAt: number | null
  username: string | null
  role: string | null
}

export const useAuthStore = defineStore('auth', () => {
  const accessToken = ref<string | null>(localStorage.getItem('accessToken'))
  const refreshToken = ref<string | null>(localStorage.getItem('refreshToken'))
  const userId = ref<number | null>(localStorage.getItem('userId') ? parseInt(localStorage.getItem('userId')!, 10) : null)
  const expiresAt = ref<number | null>(localStorage.getItem('expiresAt') ? parseInt(localStorage.getItem('expiresAt')!, 10) : null)

  const isAuthenticated = computed(() => {
    if (!accessToken.value || !expiresAt.value) return false
    return Date.now() < expiresAt.value * 1000
  })

  function setToken(accessTokenValue: string, refreshTokenValue: string, userIdValue: number, expiresIn: number) {
    const now = Date.now()
    const expireTime = now / 1000 + expiresIn
    accessToken.value = accessTokenValue
    refreshToken.value = refreshTokenValue
    userId.value = userIdValue
    expiresAt.value = expireTime

    // Save to localStorage
    localStorage.setItem('accessToken', accessTokenValue)
    localStorage.setItem('refreshToken', refreshTokenValue)
    localStorage.setItem('userId', userIdValue.toString())
    localStorage.setItem('expiresAt', expireTime.toString())
  }

  function clearToken() {
    accessToken.value = null
    refreshToken.value = null
    userId.value = null
    expiresAt.value = null

    // Remove from localStorage
    localStorage.removeItem('accessToken')
    localStorage.removeItem('refreshToken')
    localStorage.removeItem('userId')
    localStorage.removeItem('expiresAt')
  }

  return {
    accessToken,
    refreshToken,
    userId,
    expiresAt,
    isAuthenticated,
    setToken,
    clearToken
  }
})
