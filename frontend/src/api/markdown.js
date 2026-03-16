import api from './files'

// 获取 Markdown 文件内容
export function getMarkdownContent(path) {
  return api.get(`/files/markdown${path}`)
}

export default api
