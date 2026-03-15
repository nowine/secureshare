import axios from 'axios'

const api = axios.create({
  baseURL: '/api'
})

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

export default api
