<script setup lang="ts">
defineProps<{ value: number }>()
</script>
<template>
  <div class="track" aria-hidden="true">
    <div :style="{ width: Math.min(100, Math.max(0, value)) + '%' }" />
  </div>
</template>
<style scoped>
.track {
  background: var(--border-color);
  height: 6px;
  border-radius: 1px;
  overflow: hidden;
}
.track div {
  height: 100%;
  background: currentColor;
}
</style>
