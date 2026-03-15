<template>
  <div class="file-manager">
    <!-- 头部工具栏 -->
    <div class="toolbar flex items-center justify-between mb-4 p-4 bg-white rounded-lg shadow">
      <div class="flex items-center space-x-4">
        <button 
          @click="goUp" 
          :disabled="currentPath === '/'"
          class="px-4 py-2 bg-gray-100 hover:bg-gray-200 rounded disabled:opacity-50 disabled:cursor-not-allowed"
        >
          ← 返回上级
        </button>
        <span class="text-gray-600">当前路径: {{ currentPath }}</span>
      </div>
      <button 
        @click="refresh"
        class="px-4 py-2 bg-blue-500 hover:bg-blue-600 text-white rounded"
      >
        刷新
      </button>
    </div>

    <!-- 文件列表 -->
    <div class="file-list bg-white rounded-lg shadow overflow-hidden">
      <table class="min-w-full">
        <thead class="bg-gray-50">
          <tr>
            <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">名称</th>
            <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">大小</th>
            <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">修改时间</th>
            <th class="px-6 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">操作</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-gray-200">
          <tr v-if="loading" class="animate-pulse">
            <td colspan="4" class="px-6 py-4 text-center text-gray-500">加载中...</td>
          </tr>
          <tr v-else-if="files.length === 0">
            <td colspan="4" class="px-6 py-4 text-center text-gray-500">目录为空</td>
          </tr>
          <tr 
            v-else 
            v-for="file in files" 
            :key="file.path"
            class="hover:bg-gray-50"
          >
            <td class="px-6 py-4 whitespace-nowrap">
              <div class="flex items-center">
                <span class="text-2xl mr-2">{{ file.is_dir ? '📁' : getFileIcon(file.extension) }}</span>
                <span 
                  class="text-blue-600 cursor-pointer hover:underline"
                  @click="file.is_dir ? navigateTo(file.path) : downloadFile(file.path)"
                >
                  {{ file.name }}
                </span>
              </div>
            </td>
            <td class="px-6 py-4 whitespace-nowrap text-gray-500">
              {{ file.is_dir ? '-' : formatSize(file.size) }}
            </td>
            <td class="px-6 py-4 whitespace-nowrap text-gray-500">
              {{ formatDate(file.modified) }}
            </td>
            <td class="px-6 py-4 whitespace-nowrap text-right">
              <button 
                v-if="!file.is_dir"
                @click="downloadFile(file.path)"
                class="text-blue-600 hover:text-blue-800 mr-2"
              >
                下载
              </button>
              <button 
                @click="deleteFile(file)"
                class="text-red-600 hover:text-red-800"
              >
                删除
              </button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- 上传区域 -->
    <div class="upload-area mt-4 p-4 bg-white rounded-lg shadow">
      <h3 class="text-lg font-medium mb-2">上传文件</h3>
      <input 
        type="file" 
        @change="handleFileSelect"
        class="block w-full text-sm text-gray-500
          file:mr-4 file:py-2 file:px-4
          file:rounded-full file:border-0
          file:text-sm file:font-semibold
          file:bg-blue-50 file:text-blue-700
          hover:file:bg-blue-100"
      />
      <button 
        @click="uploadSelectedFile"
        :disabled="!selectedFile || uploading"
        class="mt-2 px-4 py-2 bg-green-500 hover:bg-green-600 text-white rounded disabled:opacity-50"
      >
        {{ uploading ? '上传中...' : '上传' }}
      </button>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { listFiles, downloadFile, uploadFile, deleteFile as apiDeleteFile } from '@/api/files'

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

// 下载文件
async function download(path) {
  try {
    const res = await downloadFile(path)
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
  padding: 1rem;
}
</style>
