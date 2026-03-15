import { createRouter, createWebHistory } from 'vue-router'
import FileList from '@/views/FileList.vue'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: '/',
      name: 'files',
      component: FileList
    }
  ]
})

export default router
