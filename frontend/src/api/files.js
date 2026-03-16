import axios from 'axios'

const api = axios.create({
  baseURL: '/api'
})

// 请求拦截器 - 添加 Token
api.interceptors.request.use(
  (config) => {
    const token = localStorage.getItem('token')
    if (token) {
      config.headers.Authorization = `Bearer ${token}`
    }
    return config
  },
  (error) => {
    return Promise.reject(error)
  }
)

// 响应拦截器 - 处理 401
api.interceptors.response.use(
  (response) => response,
  (error) => {
    if (error.response?.status === 401) {
      // 清除 token 并跳转到登录页
      localStorage.removeItem('token')
      window.location.href = '/login'
    }
    return Promise.reject(error)
  }
)

// 文件列表
export function listFiles(path = '/') {
  return api.get('/files/list', { params: { path } })
}

// 文件下载
export function downloadFile(path) {
  return api.get(`/files/download${path}`, {
    responseType: 'blob'
  })
}

// 文件上传
export function uploadFile(file, path = '/') {
  const formData = new FormData()
  formData.append('file', file)
  formData.append('path', path)
  return api.post('/files/upload', formData, {
    headers: { 'Content-Type': 'multipart/form-data' }
  })
}

// 删除文件
export function deleteFile(path) {
  return api.delete(`/files/delete${path}`)
}

// 登录
export function login(username, password) {
  return api.post('/auth/login', { username, password })
}

export default api
