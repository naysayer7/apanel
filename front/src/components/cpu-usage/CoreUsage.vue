<script setup lang="ts">
import ProgressBar from '../ProgressBar.vue'
defineProps<{ coreIndex: number; value: number }>()
</script>
<template>
  <div class="core mono">
    <span class="muted">{{ String(coreIndex).padStart(2, '0') }}</span
    ><ProgressBar
      :value="value"
      :style="{
        color:
          value >= 80
            ? 'var(--danger-color)'
            : value >= 50
              ? 'var(--warning-color)'
              : 'var(--success-color)',
      }"
    /><span>{{ value.toFixed(0) }}%</span>
  </div>
</template>
<style scoped>
.core {
  display: grid;
  grid-template-columns: auto 1fr 4ch;
  align-items: center;
  gap: 5px;
  text-align: right;
  font-size: 11px;
}
</style>
