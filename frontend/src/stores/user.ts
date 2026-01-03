import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import api from '../services/api'

interface User {
  id: string
  email: string
  name: string
  phone?: string
  memberLevel?: string
  points?: number
  created_at: string
}

export const useUserStore = defineStore('user', () => {
  const token = ref<string | null>(localStorage.getItem('token'))
  const user = ref<User | null>(null)

  const isLoggedIn = computed(() => !!token.value)

  function init() {
    const savedUser = localStorage.getItem('user')
    if (savedUser) {
      try {
        user.value = JSON.parse(savedUser)
      } catch {
        localStorage.removeItem('user')
      }
    }
  }

  async function login(email: string, password: string) {
    const response = await api.post('/api/auth/login', {
      email,
      password
    })

    if (response.data.code === 0) {
      token.value = response.data.data.token
      user.value = response.data.data.user
      localStorage.setItem('token', token.value!)
      localStorage.setItem('user', JSON.stringify(user.value))
      return true
    }
    return false
  }

  async function register(data: { email: string; password: string; name: string; phone?: string }) {
    const response = await api.post('/api/auth/register', data)

    if (response.data.code === 0) {
      token.value = response.data.data.token
      user.value = response.data.data.user
      localStorage.setItem('token', token.value!)
      localStorage.setItem('user', JSON.stringify(user.value))
      return true
    }
    return false
  }

  async function fetchUser() {
    if (!token.value) return false

    try {
      const response = await api.get('/api/auth/me', {
        headers: { Authorization: `Bearer ${token.value}` }
      })

      if (response.data.code === 0) {
        user.value = response.data.data
        localStorage.setItem('user', JSON.stringify(user.value))
        return true
      }
    } catch {
      logout()
    }
    return false
  }

  function logout() {
    token.value = null
    user.value = null
    localStorage.removeItem('token')
    localStorage.removeItem('user')
  }

  function getAuthHeaders() {
    return token.value ? { Authorization: `Bearer ${token.value}` } : {}
  }

  init()

  return {
    token,
    user,
    isLoggedIn,
    init,
    login,
    register,
    fetchUser,
    logout,
    getAuthHeaders
  }
})

