import { createRouter, createWebHistory } from 'vue-router'
import FileList from '@/views/FileList.vue'
import MarkdownPreview from '@/views/MarkdownPreview.vue'
import Login from '@/views/Login.vue'
import { useAuthStore } from '@/stores/auth'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: '/',
      name: 'files',
      component: FileList,
      meta: { requiresAuth: true }
    },
    {
      path: '/markdown',
      name: 'markdown',
      component: MarkdownPreview,
      meta: { requiresAuth: true }
    },
    {
      path: '/login',
      name: 'login',
      component: Login
    }
  ]
})

// 路由守卫
router.beforeEach((to, from, next) => {
  const authStore = useAuthStore()
  
  if (to.meta.requiresAuth && !authStore.isLoggedIn) {
    // 需要登录但未登录，跳转到登录页
    next({ name: 'login', query: { redirect: to.fullPath } })
  } else if (to.name === 'login' && authStore.isLoggedIn) {
    // 已登录但访问登录页，跳转到首页
    next({ name: 'files' })
  } else {
    next()
  }
})

export default router
