<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'

const router = useRouter()
const authStore = useAuthStore()

const username = ref('')
const password = ref('')
const error = ref('')

const login = async () => {
  try {
    const response = await fetch(`${import.meta.env.VITE_API_BASE_URL}/api/login`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({
        username: username.value,
        password: password.value,
      }),
    })

    if (!response.ok) {
      const data = await response.json()
      error.value = data.error || 'Login failed'
      return
    }

    const data = await response.json()
    // Extract expires in seconds
    const accessExpiresIn = data.access_expires_in ? parseInt(data.access_expires_in.replace(/[a-zA-Z]+/g, ''), 10) : 900 // Default 15 minutes
    authStore.setToken(data.access_token, data.refresh_token, data.user_id, accessExpiresIn)
    
    // Redirect to QSL list
    router.push('/qsl')
  } catch (err) {
    error.value = 'Network error occurred'
    console.error(err)
  }
}
</script>

<template>
  <div style="max-width: 400px; margin: 2rem auto; padding: 2rem;">
    <h1>Login</h1>
    
    <div v-if="error" style="color: red; margin-bottom: 1rem;">
      {{ error }}
    </div>
    
    <form @submit.prevent="login">
      <div style="margin-bottom: 1rem;">
        <label for="username" style="display: block; margin-bottom: 0.5rem;">Username</label>
        <input
          id="username"
          v-model="username"
          type="text"
          placeholder="testuser"
          style="width: 100%; padding: 0.5rem; font-size: 1rem;"
          required
        />
      </div>
      
      <div style="margin-bottom: 1rem;">
        <label for="password" style="display: block; margin-bottom: 0.5rem;">Password</label>
        <input
          id="password"
          v-model="password"
          type="password"
          placeholder="testpass"
          style="width: 100%; padding: 0.5rem; font-size: 1rem;"
          required
        />
      </div>
      
      <button
        type="submit"
        style="width: 100%; padding: 0.75rem; font-size: 1rem; background-color: #3498db; color: white; border: none; border-radius: 4px; cursor: pointer;"
      >
        Login
      </button>
    </form>
  </div>
</template>
