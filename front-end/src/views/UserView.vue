<script setup lang="ts">
import { useAuthStore } from '../stores/auth'
import { useRouter } from 'vue-router'

const authStore = useAuthStore()
const router = useRouter()

if (!authStore.isAuthenticated) {
  router.push('/login')
}
</script>

<template>
  <div class="user-container">
    <h1>用户管理</h1>
    <div class="user-info">
      <h2>当前用户</h2>
      <!-- <p>用户名: <strong>{{ authStore.username }}</strong></p>
      <p>角色: <strong>{{ authStore.role }}</strong></p> -->
      <p>认证状态: <strong>{{ authStore.isAuthenticated ? '已认证' : '未认证' }}</strong></p>
    </div>
  </div>
</template>

<style scoped>
.user-container {
  max-width: 800px;
  margin: 0 auto;
}

.user-info {
  margin-top: 2rem;
  padding: 1.5rem;
  background: #f5f5f5;
  border-radius: 8px;
}
</style>
