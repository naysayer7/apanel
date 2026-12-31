<script setup lang="ts">
import ProgressBar from '../ProgressBar.vue'
defineProps<{ compact: boolean; coreIndex: number; value: number }>()
</script>
<template>
  <div class="core mono" :class="{ compact }">
    <span class="muted">{{ String(coreIndex).padStart(2, '0') }}</span
    ><ProgressBar
      :vertical="compact"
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
@media (max-width: 700px) {
  .compact {
    display: block;
    flex: 1;
    min-width: 0;
  }
  .compact span {
    display: none;
  }
  .compact .track {
    height: 36px;
  }
}
</style>
