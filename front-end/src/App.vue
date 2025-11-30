<script setup lang="ts">
import { RouterLink, RouterView } from 'vue-router'
import { useAuthStore } from './stores/auth'
import { useRouter } from 'vue-router'

const authStore = useAuthStore()
const router = useRouter()

const logout = () => {
  authStore.clearToken()
  router.push('/login')
}
</script>

<template>
  <div>
    <header style="display: grid; grid-template-columns: auto 1fr auto; align-items: center; padding: 1rem; background-color: #f5f5f5;">
      <div style="display: flex; align-items: center;">
        <img alt="QSL logo" class="logo" src="@/assets/logo.svg" width="100" height="100" />
      </div>

      <div style="text-align: center;">
        <h1 style="margin: 0;">QSL Log</h1>
      </div>

      <nav>
        <div v-if="authStore.isAuthenticated">
          <button
            @click="logout"
            style="background: none; border: none; color: #e74c3c; cursor: pointer; padding: 0 1rem;"
          >
            Logout
          </button>
        </div>

      </nav>
    </header>

    <main style="padding: 2rem;">
      <RouterView />
    </main>
  </div>
</template>

<style scoped>
header {
  line-height: 1.5;
  max-height: 100vh;
}

.logo {
  display: block;
  margin: 0 auto 2rem;
}

nav {
  width: 100%;
  font-size: 12px;
  text-align: center;
  margin-top: 2rem;
}

nav a.router-link-exact-active {
  color: var(--color-text);
}

nav a.router-link-exact-active:hover {
  background-color: transparent;
}

nav a {
  display: inline-block;
  padding: 0 1rem;
  border-left: 1px solid var(--color-border);
}

nav a:first-of-type {
  border: 0;
}

@media (min-width: 1024px) {
  header {
    display: flex;
    place-items: center;
    padding-right: calc(var(--section-gap) / 2);
  }

  .logo {
    margin: 0 2rem 0 0;
  }

  header .wrapper {
    display: flex;
    place-items: flex-start;
    flex-wrap: wrap;
  }

  nav {
    text-align: left;
    margin-left: -1rem;
    font-size: 1rem;

    padding: 1rem 0;
    margin-top: 1rem;
  }
}
</style>
