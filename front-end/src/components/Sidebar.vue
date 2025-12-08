<script setup lang="ts">
import { ref } from 'vue'
import { RouterLink } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import { useRouter } from 'vue-router'

const isExpanded = ref(false) // Sidebar expanded state
const authStore = useAuthStore()
const router = useRouter()

// Logout function
const logout = () => {
  authStore.clearToken()
  router.push('/login')
  isExpanded.value = false // Collapse sidebar after logout
}

const toggleSidebar = () => {
  isExpanded.value = !isExpanded.value
}
</script>

<template>
  <div>
    <!-- 侧边栏切换按钮 - 仅登录后显示 -->
    <button
      v-if="authStore.isAuthenticated"
      @click="toggleSidebar"
      class="sidebar-toggle"
      aria-label="Toggle sidebar"
    >
      <div class="bar"></div>
      <div class="bar"></div>
      <div class="bar"></div>
    </button>

    <!-- 侧边栏遮罩层 - 仅登录后显示且展开时 -->
    <div
      v-if="authStore.isAuthenticated && isExpanded"
      @click="toggleSidebar"
      class="sidebar-overlay"
    ></div>

    <!-- 侧边栏内容 - 仅登录后显示，始终在左侧，宽度随展开/折叠变化 -->
    <aside
      v-if="authStore.isAuthenticated"
      class="sidebar"
      :class="{ expanded: isExpanded }"
    >
      <div class="sidebar-content">
        <div class="sidebar-header">
          <h2 v-if="isExpanded">菜单</h2>
          <button
            @click="toggleSidebar"
            class="sidebar-expand-btn"
            aria-label="Toggle sidebar"
            v-if="!isExpanded"
          >
            ➡️
          </button>
        </div>

        <nav class="sidebar-nav">
          <RouterLink
            to="/qsl"
            class="nav-item"
            active-class="active"
          >
            <div class="nav-icon">📋</div>
            <span>通联记录</span>
          </RouterLink>

          <RouterLink
            to="/user"
            class="nav-item"
            active-class="active"
          >
            <div class="nav-icon">👤</div>
            <span>用户管理</span>
          </RouterLink>

          <RouterLink
            to="/about"
            class="nav-item"
            active-class="active"
          >
            <div class="nav-icon">ℹ️</div>
            <span>关于</span>
          </RouterLink>

          <!-- Logout button -->
          <div
            @click="logout"
            class="nav-item"
            style="color: #e74c3c; cursor: pointer;"
          >
            <div class="nav-icon">🚪</div>
            <span>退出登录</span>
          </div>
        </nav>
      </div>
    </aside>
  </div>
</template>

<style scoped>
  /* 侧边栏切换按钮 */
  .sidebar-toggle {
    position: fixed;
    top: 1.5rem;
    left: 1.5rem;
    background: #3498db;
    color: white;
    border: none;
    padding: 0.75rem;
    border-radius: 8px;
    cursor: pointer;
    z-index: 1001;
    box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
    transition: background 0.3s ease;
  }

  .sidebar-toggle:hover {
    background: #2980b9;
  }

  .bar {
    width: 25px;
    height: 3px;
    background: white;
    margin: 4px 0;
    transition: 0.3s;
  }

  /* 遮罩层 */
  .sidebar-overlay {
    position: fixed;
    top: 0;
    left: 0;
    right: 0;
    bottom: 0;
    background: rgba(0, 0, 0, 0.5);
    z-index: 1000;
  }

  /* 侧边栏 */
  .sidebar {
    position: fixed;
    top: 0;
    left: 0;
    width: 80px; /* Collapsed width: narrow bar */
    height: 100vh;
    background: white;
    box-shadow: 2px 0 10px rgba(0, 0, 0, 0.1);
    z-index: 1002;
    transition: width 0.3s ease; /* Transition width instead of transform */
    overflow-y: auto;
  }

  /* Expanded sidebar */
  .sidebar.expanded {
    width: 220px; /* Expanded width: max 360px */
  }

  /* 侧边栏内容 */
  .sidebar-content {
    padding: 1rem;
  }

  /* 侧边栏头部 */
  .sidebar-header {
    display: flex;
    justify-content: center;
    align-items: left;
    padding: 1rem 0;
    border-bottom: 1px solid #eee;
  }

  /* 侧边栏展开按钮 */
  .sidebar-expand-btn {
    background: none;
    border: none;
    font-size: 1.5rem;
    color: #666;
    cursor: pointer;
    padding: 0;
    width: 100%;
    text-align: center;
  }

  .sidebar-header h2 {
    margin: 0;
    color: #333;
  }

  .close-btn {
    background: none;
    border: none;
    font-size: 1.5rem;
    color: #666;
    cursor: pointer;
    padding: 0;
  }

  /* 导航 */
  .sidebar-nav {
    margin-top: 2rem;
  }

  .nav-item {
    display: flex;
    align-items: center;
    padding: 1rem;
    margin-bottom: 0.5rem;
    text-decoration: none;
    color: #333;
    border-radius: 8px;
    transition: background 0.3s ease;
  }

  /* Hide navigation text when collapsed */
  .nav-item span {
    display: block;
    transition: opacity 0.3s ease, width 0.3s ease, padding 0.3s ease, margin 0.3s ease;
    opacity: 1;
    min-width: auto; /* Allow width to change */
  }

  .sidebar:not(.expanded) .nav-item span {
    opacity: 0;
    width: 0;
    overflow: hidden;
    padding: 0;
    margin: 0;
  }

  /* Center icons when collapsed and maintain consistent height */
  .sidebar:not(.expanded) .nav-item {
    justify-content: center;
  }

  /* Ensure consistent height for nav items regardless of state */
  .nav-item {
    min-height: 48px; /* Adjust this value to match your design */
    box-sizing: border-box; /* Ensure padding is included in height calculation */
  }

  .nav-item:hover {
    background: #f5f5f5;
  }

  .nav-item.active {
    background: #3498db;
    color: white;
  }

  /* 导航图标 */
  .nav-icon {
    margin-right: 0.75rem;
    font-size: 1.25rem;
  }
</style>
