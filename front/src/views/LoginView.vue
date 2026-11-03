<script setup lang="ts">
import { auth } from '@/api/auth'
import type { ApiErrorResponse } from '@/api/client'
import router from '@/router'
import { ref } from 'vue'
import { useRoute } from 'vue-router'

const route = useRoute()
const password = ref<string>('')
const error = ref<string>()
const pending = ref(false)

/** The page that sent the user here, only if it is a path of this app */
function redirectTarget(): string {
  const redirect = route.query.redirect
  if (typeof redirect === 'string' && redirect.startsWith('/') && !redirect.startsWith('//')) {
    return redirect
  }
  return '/'
}

async function handleLogin() {
  pending.value = true
  error.value = undefined
  try {
    await auth(password.value)
    router.replace(redirectTarget())
  } catch (e) {
    const status = (e as ApiErrorResponse).status
    error.value = status === 401 ? 'Wrong password' : (e as ApiErrorResponse).message
  } finally {
    pending.value = false
  }
}
</script>

<template>
  <div class="login-wrapper">
    <form @submit.prevent="handleLogin">
      <input v-model="password" type="password" placeholder="Password" autofocus />
      <button type="submit" :disabled="pending">Login</button>
      <div v-if="error" class="error">{{ error }}</div>
    </form>
  </div>
</template>

<style scoped>
.error {
  color: var(--danger-color);
  margin-top: 8px;
}
</style>
