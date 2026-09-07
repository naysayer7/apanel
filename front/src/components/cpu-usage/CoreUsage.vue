<script setup lang="ts">
import { computed } from 'vue'
import ProgressBar from '../ProgressBar.vue'
import { padLeft } from '@/utils/string.ts'

const { coreIndex, value } = defineProps<{
  coreIndex: number
  value: number
}>()

const usageColor = computed(() => {
  if (value < 50) {
    return 'green'
  } else if (value < 80) {
    return 'orange'
  } else {
    return 'red'
  }
})
</script>

<template>
  <div class="core-usage-wrapper">
    <ProgressBar :value="value" :style="{ color: usageColor }">
      <template #left>
        <div class="number">{{ padLeft(coreIndex.toString(), 2, '0') }}</div>
      </template>
      <template #right>
        <div class="percentage">{{ padLeft(value.toFixed(0), 2, '0') }}%</div>
      </template>
    </ProgressBar>
  </div>
</template>

<style scoped>
.core-usage-wrapper {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 4px;

  width: 100%;
  height: 100%;
}
</style>
