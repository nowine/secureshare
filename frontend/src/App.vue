<template>
  <div class="min-h-screen bg-gray-50">
    <header class="bg-white shadow">
      <div class="max-w-7xl mx-auto py-4 px-4 flex justify-between items-center">
        <h1 class="text-2xl font-bold text-gray-900">SecureShare</h1>
        <button 
          v-if="authStore.isLoggedIn"
          @click="handleLogout"
          class="px-4 py-2 bg-red-500 hover:bg-red-600 text-white rounded text-sm"
        >
          退出登录
        </button>
      </div>
    </header>
    <main>
      <router-view />
    </main>
  </div>
</template>

<script setup>
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const router = useRouter()
const authStore = useAuthStore()

function handleLogout() {
  authStore.logout()
  router.push('/login')
}
</script>
