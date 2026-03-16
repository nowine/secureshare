import axios from 'axios'

const api = axios.create({
  baseURL: '/api'
})

// 登录
export function login(username, password) {
  return api.post('/auth/login', { username, password })
}

// 检查 token
export function getCurrentUser() {
  return api.get('/auth/me')
}

export default api
