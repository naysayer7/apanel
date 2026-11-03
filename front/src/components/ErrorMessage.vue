<script setup lang="ts">
import type { ApiErrorResponse } from '@/api/client'

defineProps<{
  error?: ApiErrorResponse
}>()

const emit = defineEmits<{
  (e: 'dismiss'): void
}>()
</script>

<template>
  <div v-if="error" class="error-message">
    <div class="header">
      <strong>{{ error.message }}</strong>
      <button class="secondary" @click="emit('dismiss')">Dismiss</button>
    </div>
    <pre v-if="error.details">{{ error.details }}</pre>
  </div>
</template>

<style scoped>
.error-message {
  border: var(--border-size) solid var(--danger-color);
  border-radius: var(--border-radius);
  padding: 8px 12px;
  margin-bottom: 16px;
}

.header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 16px;
}

pre {
  margin: 8px 0 0;
  white-space: pre-wrap;
  word-break: break-word;
}
</style>
