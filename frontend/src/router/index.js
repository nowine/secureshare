import { createRouter, createWebHistory } from 'vue-router'
import FileList from '@/views/FileList.vue'
import MarkdownPreview from '@/views/MarkdownPreview.vue'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: '/',
      name: 'files',
      component: FileList
    },
    {
      path: '/markdown',
      name: 'markdown',
      component: MarkdownPreview
    }
  ]
})

export default router
