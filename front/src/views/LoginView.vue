<script setup lang="ts">
import { auth } from '@/api/auth'
import router from '@/router'
import { ref } from 'vue'

const password = ref<string>('')

async function handleLogin() {
  await auth(password.value)
  router.push('/')
}
</script>

<template>
  <div class="login-wrapper">
    <form @submit.prevent="handleLogin">
      <input type="passwrod" placeholder="Password" v-model="password" />
      <button type="submit">Login</button>
    </form>
  </div>
</template>

<style scoped></style>
