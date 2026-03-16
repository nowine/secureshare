import { fileURLToPath, URL } from 'node:url'
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

export default defineConfig({
  plugins: [vue()],
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url))
    }
  },
  build: {
    // 代码分割优化
    rollupOptions: {
      output: {
        manualChunks: {
          // 核心 Vue
          'vue-vendor': ['vue', 'vue-router', 'pinia'],
          // Markdown 相关
          'markdown': ['marked'],
          // Mermaid 单独打包（按需加载）
          'mermaid': ['mermaid']
        }
      }
    },
    // 启用压缩（使用默认的 esbuild）
    minify: 'esbuild',
    chunkSizeWarningLimit: 500
  },
  server: {
    proxy: {
      '/api': {
        target: 'http://localhost:8080',
        changeOrigin: true
      }
    }
  }
})
