<script setup lang="ts">
import { computed, inject, type Ref } from 'vue'
import ProgressBar from '../ProgressBar.vue'
const props = defineProps<{ ids: string[] }>()
const readings = inject<Ref<Record<string, number>>>('cpu')!
const value = computed(() => {
  if (!props.ids.length || props.ids.some((id) => readings.value[id] === undefined))
    return undefined
  return props.ids.reduce((total, id) => total + readings.value[id]!, 0)
})
</script>
<template>
  <td class="num mono">
    <div v-if="value !== undefined" class="cpu">
      <ProgressBar
        :value="value"
        :style="{
          color:
            value >= 80
              ? 'var(--danger-color)'
              : value >= 50
                ? 'var(--warning-color)'
                : 'var(--success-color)',
        }"
      />{{ value.toFixed(1) }}%
    </div>
    <span v-else class="muted">—</span>
  </td>
</template>
<style scoped>
.cpu {
  display: grid;
  grid-template-columns: 58px 7ch;
  align-items: center;
  justify-content: end;
  gap: 6px;
}
.track {
  height: 4px;
}
@media (max-width: 1150px) {
  .cpu {
    grid-template-columns: 1fr;
    font-size: 11px;
  }
  .track {
    grid-row: 2;
    margin-left: 4px;
  }
}
</style>
