<template>
  <div class="file-manager">
    <!-- 头部工具栏 -->
    <div class="toolbar flex flex-col sm:flex-row items-stretch sm:items-center justify-between gap-2 mb-4 p-4 bg-white rounded-lg shadow">
      <div class="flex items-center gap-2">
        <button 
          @click="goUp" 
          :disabled="currentPath === '/'"
          class="px-3 py-2 text-sm bg-gray-100 hover:bg-gray-200 rounded disabled:opacity-50 disabled:cursor-not-allowed"
        >
          ← 返回
        </button>
        <span class="text-gray-600 text-sm truncate">{{ currentPath }}</span>
      </div>
      <button 
        @click="refresh"
        class="px-4 py-2 bg-blue-500 hover:bg-blue-600 text-white rounded text-sm"
      >
        刷新
      </button>
    </div>

    <!-- 文件列表 - 移动端卡片式布局 -->
    <div class="file-list bg-white rounded-lg shadow overflow-hidden">
      <!-- 加载状态 -->
      <div v-if="loading" class="p-4 text-center text-gray-500">
        加载中...
      </div>
      
      <!-- 空目录 -->
      <div v-else-if="files.length === 0" class="p-4 text-center text-gray-500">
        目录为空
      </div>
      
      <!-- 文件列表 - 桌面端表格 -->
      <div class="hidden md:block overflow-x-auto">
        <table class="min-w-full">
          <thead class="bg-gray-50">
            <tr>
              <th class="px-4 py-3 text-left text-xs font-medium text-gray-500 uppercase">名称</th>
              <th class="px-4 py-3 text-left text-xs font-medium text-gray-500">大小</th>
              <th class="px-4 py-3 text-left text-xs font-medium text-gray-500">修改时间</th>
              <th class="px-4 py-3 text-right text-xs font-medium text-gray-500">操作</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-gray-200">
            <tr 
              v-for="file in files" 
              :key="file.path"
              class="hover:bg-gray-50"
            >
              <td class="px-4 py-3">
                <div class="flex items-center">
                  <span class="text-xl mr-2">{{ file.is_dir ? '📁' : getFileIcon(file.extension) }}</span>
                  <span 
                    class="text-blue-600 cursor-pointer hover:underline"
                    @click="handleFileClick(file)"
                  >
                    {{ file.name }}
                  </span>
                </div>
              </td>
              <td class="px-4 py-3 text-gray-500 text-sm">
                {{ file.is_dir ? '-' : formatSize(file.size) }}
              </td>
              <td class="px-4 py-3 text-gray-500 text-sm">
                {{ formatDate(file.modified) }}
              </td>
              <td class="px-4 py-3 text-right">
                <button 
                  v-if="!file.is_dir"
                  @click="downloadFile(file.path)"
                  class="text-blue-600 hover:text-blue-800 text-sm mr-2"
                >
                  下载
                </button>
                <button 
                  @click="deleteFile(file)"
                  class="text-red-600 hover:text-red-800 text-sm"
                >
                  删除
                </button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      
      <!-- 移动端卡片式列表 -->
      <div class="md:hidden">
        <div 
          v-for="file in files" 
          :key="file.path"
          class="file-card p-3 border-b border-gray-200"
        >
          <div class="flex items-start justify-between gap-2">
            <div class="flex items-center min-w-0 flex-1">
              <span class="text-2xl mr-2 shrink-0">{{ file.is_dir ? '📁' : getFileIcon(file.extension) }}</span>
              <span 
                class="text-blue-600 cursor-pointer hover:underline truncate"
                @click="handleFileClick(file)"
              >
                {{ file.name }}
              </span>
            </div>
            <div class="flex gap-2 shrink-0">
              <button 
                v-if="!file.is_dir"
                @click="downloadFile(file.path)"
                class="px-2 py-1 text-xs bg-blue-100 text-blue-700 rounded"
              >
                下载
              </button>
              <button 
                @click="deleteFile(file)"
                class="px-2 py-1 text-xs bg-red-100 text-red-700 rounded"
              >
                删除
              </button>
            </div>
          </div>
          <div class="mt-1 text-xs text-gray-500 flex gap-3">
            <span>{{ file.is_dir ? '文件夹' : formatSize(file.size) }}</span>
            <span>{{ formatDate(file.modified) }}</span>
          </div>
        </div>
      </div>
    </div>

    <!-- 上传区域 -->
    <div class="upload-area mt-4 p-4 bg-white rounded-lg shadow">
      <h3 class="text-base font-medium mb-2">上传文件</h3>
      <input 
        type="file" 
        @change="handleFileSelect"
        class="block w-full text-xs text-gray-500
          file:mr-2 file:py-1.5 file:px-3
          file:rounded file:border-0
          file:text-xs file:font-medium
          file:bg-blue-50 file:text-blue-700
          hover:file:bg-blue-100"
      />
      <button 
        @click="uploadSelectedFile"
        :disabled="!selectedFile || uploading"
        class="mt-2 px-4 py-2 bg-green-500 hover:bg-green-600 text-white rounded text-sm disabled:opacity-50"
      >
        {{ uploading ? '上传中...' : '上传' }}
      </button>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
// 从 API 导入
import { listFiles, downloadFile as downloadApi, uploadFile, deleteFile as apiDeleteFile } from '@/api/files'

const router = useRouter()

const currentPath = ref('/')
const files = ref([])
const loading = ref(false)
const selectedFile = ref(null)
const uploading = ref(false)

// 获取文件列表
async function fetchFiles() {
  loading.value = true
  try {
    const res = await listFiles(currentPath.value)
    files.value = res.data.items || []
  } catch (err) {
    console.error('获取文件列表失败:', err)
    alert('获取文件列表失败')
  } finally {
    loading.value = false
  }
}

// 下载文件
async function downloadFile(path) {
  try {
    const res = await downloadApi(path)
    const url = window.URL.createObjectURL(new Blob([res.data]))
    const link = document.createElement('a')
    link.href = url
    link.setAttribute('download', path.split('/').pop())
    document.body.appendChild(link)
    link.click()
    link.remove()
    window.URL.revokeObjectURL(url)
  } catch (err) {
    console.error('下载失败:', err)
    alert('下载失败')
  }
}

// 导航到目录
function navigateTo(path) {
  currentPath.value = path
  fetchFiles()
}

// 返回上级
function goUp() {
  if (currentPath.value === '/') return
  const parts = currentPath.value.split('/').filter(Boolean)
  parts.pop()
  currentPath.value = '/' + parts.join('/')
  fetchFiles()
}

// 刷新
function refresh() {
  fetchFiles()
}

// 点击文件处理
function handleFileClick(file) {
  if (file.is_dir) {
    navigateTo(file.path)
  } else if (file.extension === '.md') {
    // Markdown 文件跳转到预览页面
    router.push({ 
      path: '/markdown', 
      query: { path: file.path } 
    })
  } else {
    downloadFile(file.path)
  }
}

// 删除文件
async function deleteFile(file) {
  if (!confirm(`确定要删除 ${file.name} 吗?`)) return
  try {
    await apiDeleteFile(file.path)
    alert('删除成功')
    fetchFiles()
  } catch (err) {
    console.error('删除失败:', err)
    alert('删除失败')
  }
}

// 选择文件
function handleFileSelect(event) {
  selectedFile.value = event.target.files[0]
}

// 上传文件
async function uploadSelectedFile() {
  if (!selectedFile.value) return
  uploading.value = true
  try {
    await uploadFile(selectedFile.value, currentPath.value)
    alert('上传成功')
    selectedFile.value = null
    fetchFiles()
  } catch (err) {
    console.error('上传失败:', err)
    alert('上传失败')
  } finally {
    uploading.value = false
  }
}

// 工具函数
function formatSize(bytes) {
  if (bytes === 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
}

function formatDate(timestamp) {
  return new Date(timestamp).toLocaleString('zh-CN')
}

function getFileIcon(ext) {
  const icons = {
    '.md': '📝',
    '.txt': '📄',
    '.pdf': '📕',
    '.png': '🖼️',
    '.jpg': '🖼️',
    '.jpeg': '🖼️',
    '.gif': '🖼️',
    '.zip': '📦',
    '.rar': '📦'
  }
  return icons[ext] || '📄'
}

onMounted(() => {
  fetchFiles()
})
</script>

<style scoped>
.file-manager {
  max-width: 1200px;
  margin: 0 auto;
  padding: 0.75rem;
}

@media (min-width: 640px) {
  .file-manager {
    padding: 1rem;
  }
}
</style>
