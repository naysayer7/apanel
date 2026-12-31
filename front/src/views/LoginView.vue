<script setup lang="ts">
import BrandLogo from '@/components/BrandLogo.vue'
import { auth } from '@/api/auth'
import type { ApiErrorResponse } from '@/api/client'
import router from '@/router'
import { ref } from 'vue'
import { useRoute } from 'vue-router'

const hostname = location.hostname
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
      <BrandLogo /><label
        >Password<input
          v-model="password"
          type="password"
          autocomplete="current-password"
          placeholder="Enter password"
          autofocus
      /></label>
      <button type="submit" :disabled="pending">Login</button>
      <div v-if="error" class="error">{{ error }}</div>
      <footer class="dot online mono muted">{{ hostname }}</footer>
    </form>
  </div>
</template>

<style scoped>
.login-wrapper {
  min-height: 100dvh;
  display: grid;
  place-items: center;
}
form {
  width: min(352px, 95vw);
  padding: 19px;
  background: var(--bg-color);
  border: var(--border);
  border-radius: 2px;
}
label {
  display: block;
  margin: 27px 0 12px;
  font-weight: 500;
}
form input[type='password'] {
  display: block;
  width: 100%;
  height: 34px;
  margin-top: 6px;
  font-size: 13px;
  font-weight: 400;
}
button {
  width: 100%;
}
footer {
  text-align: center;
  margin: 20px 0 3px;
}
.error {
  margin-top: 8px;
  color: var(--danger-color);
}
@media (max-width: 700px) {
  form {
    width: min(350px, calc(100vw - 32px));
    padding: 24px 19px;
  }
  label {
    font-size: 13px;
    margin: 30px 0 14px;
  }
  form input[type='password'] {
    height: 46px;
    font-size: 16px;
  }
  button {
    height: 46px;
  }
  footer {
    margin-top: 26px;
    padding-top: 20px;
    border-top: var(--border);
    overflow-wrap: anywhere;
  }
}
</style>
