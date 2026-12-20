<script setup lang="ts">
import { PhTerminal } from '@phosphor-icons/vue'
</script>
<template>
  <strong><PhTerminal weight="duotone" :size="26" /><span>apanel</span></strong>
</template>
<style scoped>
strong {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 21px;
}
svg {
  background: var(--primary-color);
  color: var(--on-accent-color);
  border-radius: 3px;
  padding: 2px;
}
</style>
