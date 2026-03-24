<template>
  <div class="markdown-preview">
    <!-- 头部工具栏 -->
    <div class="toolbar flex items-center justify-between gap-2 mb-4 p-4 bg-white rounded-lg shadow">
      <button 
        @click="goBack" 
        class="px-3 py-2 text-sm bg-gray-100 hover:bg-gray-200 rounded"
      >
        ← 返回
      </button>
      <span class="text-gray-600 text-sm truncate">{{ filePath }}</span>
      <div class="w-16"></div>
    </div>

    <!-- 加载状态 -->
    <div v-if="loading" class="p-8 text-center text-gray-500">
      加载中...
    </div>

    <!-- 错误状态 -->
    <div v-else-if="error" class="p-8 text-center text-red-500">
      {{ error }}
    </div>

    <!-- Markdown 内容 -->
    <div v-else class="markdown-content bg-white rounded-lg shadow p-6">
      <div ref="contentRef" v-html="renderedContent"></div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, nextTick } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { marked } from 'marked'
import { getMarkdownContent } from '@/api/markdown'

let mermaid = null

const route = useRoute()
const router = useRouter()

const content = ref('')
const loading = ref(false)
const error = ref(null)
const contentRef = ref(null)

const filePath = computed(() => {
  return route.query.path || route.params.path || '/'
})

const renderedContent = computed(() => {
  if (!content.value) return ''
  return marked.parse(content.value)
})

// 获取 Markdown 内容
async function fetchMarkdown() {
  loading.value = true
  error.value = null
  
  try {
    const path = route.query.path || route.params.path
    if (!path) {
      error.value = '无效的文件路径'
      return
    }
    
    const res = await getMarkdownContent(path)
    if (res.data.success) {
      content.value = res.data.content
      // 先设置 loading 为 false，让 v-else 块渲染出来
      loading.value = false
      await nextTick()
      await renderMermaid()
    } else {
      error.value = res.data.error || '加载失败'
      loading.value = false
    }
  } catch (err) {
    console.error('获取 Markdown 失败:', err)
    error.value = err.response?.data?.error || '加载失败，请稍后重试'
    loading.value = false
  }
}

// 渲染 Mermaid 图表
async function renderMermaid() {
  if (!contentRef.value) return
  
  // 检查是否有 mermaid 代码块
  const hasMermaid = content.value.includes('```mermaid')
  if (!hasMermaid) return
  
  // 查找所有 mermaid 代码块
  const codeBlocks = contentRef.value.querySelectorAll('pre code')
  
  // 先收集所有需要替换的元素，避免在遍历时修改 DOM
  const replacements = []
  
  codeBlocks.forEach((codeBlock) => {
    // 检查是否是 mermaid 代码块
    if (!codeBlock.classList.contains('language-mermaid')) return
    
    // 获取 mermaid 代码
    const mermaidCode = codeBlock.textContent.trim()
    if (!mermaidCode) return
    
    // 找到父级 pre 元素
    const pre = codeBlock.closest('pre')
    if (pre) {
      replacements.push({ pre, mermaidCode })
    }
  })
  
  // 如果没有 mermaid 代码块，直接返回
  if (replacements.length === 0) return
  
  // 替换所有 mermaid 代码块为 div
  replacements.forEach((item, index) => {
    const id = `mermaid-${index}-${Date.now()}`
    const div = document.createElement('div')
    div.className = 'mermaid'
    div.id = id
    div.textContent = item.mermaidCode
    item.pre.replaceWith(div)
  })
  
  // 渲染 mermaid（动态加载）
  try {
    const mermaidModule = await import('mermaid')
    mermaid = mermaidModule.default
    
    // 初始化 mermaid
    mermaid.initialize({
      startOnLoad: false,
      theme: 'default',
      securityLevel: 'loose',
      fontFamily: 'sans-serif',
      flowchart: { useMaxWidth: true, htmlLabels: true },
      sequence: { showSequenceNumbers: true },
      gantt: { titleMargin: 25, barHeight: 20, barGap: 4, topPadding: 50, bottomPadding: 50 }
    })
    
    // 等待 DOM 更新后渲染
    await nextTick()
    
    // 使用 querySelector 运行 mermaid
    await mermaid.run({ querySelector: '.mermaid' })
  } catch (err) {
    console.error('Mermaid 渲染错误:', err)
  }
}

// 返回上一页
function goBack() {
  router.back()
}

onMounted(() => {
  fetchMarkdown()
})
</script>

<style scoped>
.markdown-preview {
  max-width: 900px;
  margin: 0 auto;
  padding: 0.75rem;
}

@media (min-width: 640px) {
  .markdown-preview {
    padding: 1rem;
  }
}

.markdown-content {
  line-height: 1.6;
}

.markdown-content :deep(h1) {
  font-size: 2em;
  font-weight: bold;
  margin: 0.67em 0;
  padding-bottom: 0.3em;
  border-bottom: 1px solid #eee;
}

.markdown-content :deep(h2) {
  font-size: 1.5em;
  font-weight: bold;
  margin: 0.83em 0;
  padding-bottom: 0.3em;
  border-bottom: 1px solid #eee;
}

.markdown-content :deep(h3) {
  font-size: 1.25em;
  font-weight: bold;
  margin: 1em 0;
}

.markdown-content :deep(p) {
  margin: 1em 0;
}

.markdown-content :deep(ul),
.markdown-content :deep(ol) {
  margin: 1em 0;
  padding-left: 2em;
}

.markdown-content :deep(li) {
  margin: 0.25em 0;
}

.markdown-content :deep(code) {
  background: #f5f5f5;
  padding: 0.2em 0.4em;
  border-radius: 3px;
  font-family: monospace;
  font-size: 0.9em;
}

.markdown-content :deep(pre) {
  background: #f5f5f5;
  padding: 1em;
  border-radius: 6px;
  overflow-x: auto;
  margin: 1em 0;
}

.markdown-content :deep(pre code) {
  background: none;
  padding: 0;
}

.markdown-content :deep(blockquote) {
  border-left: 4px solid #ddd;
  margin: 1em 0;
  padding: 0.5em 1em;
  color: #666;
}

.markdown-content :deep(table) {
  border-collapse: collapse;
  width: 100%;
  margin: 1em 0;
}

.markdown-content :deep(th),
.markdown-content :deep(td) {
  border: 1px solid #ddd;
  padding: 0.5em 1em;
  text-align: left;
}

.markdown-content :deep(th) {
  background: #f5f5f5;
}

.markdown-content :deep(a) {
  color: #0066cc;
  text-decoration: none;
}

.markdown-content :deep(a:hover) {
  text-decoration: underline;
}

.markdown-content :deep(img) {
  max-width: 100%;
  height: auto;
}

/* Mermaid 样式 */
.markdown-content :deep(.mermaid) {
  background: white;
  padding: 1em;
  margin: 1em 0;
  text-align: center;
  overflow-x: auto;
}
</style>
