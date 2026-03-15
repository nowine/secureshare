import axios from 'axios'

const api = axios.create({
  baseURL: '/api'
})

// 获取 Markdown 文件内容
export function getMarkdownContent(path) {
  return api.get(`/files/markdown${path}`)
}

export default api
