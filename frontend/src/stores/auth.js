import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { login } from '@/api/auth'

export const useAuthStore = defineStore('auth', () => {
  const token = ref(localStorage.getItem('token') || '')
  const user = ref(null)

  const isLoggedIn = computed(() => !!token.value)

  async function loginAction(username, password) {
    const res = await login(username, password)
    token.value = res.data.token
    user.value = res.data.user
    localStorage.setItem('token', token.value)
    return res.data
  }

  function logout() {
    token.value = ''
    user.value = null
    localStorage.removeItem('token')
  }

  function getToken() {
    return token.value
  }

  return {
    token,
    user,
    isLoggedIn,
    loginAction,
    logout,
    getToken
  }
})
