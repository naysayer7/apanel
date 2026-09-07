<script setup lang="ts">
import { type MemoryStats } from '@/api/system-stats'
import LoaderBlock from './LoaderBlock.vue'
import ProgressBar from './ProgressBar.vue'
import { formatBytes } from '@/utils/string.ts'
import { computed } from 'vue'

const props = defineProps<{
  stats: MemoryStats | undefined
}>()

const swapUsed = computed(() => {
  if (!props.stats) return 0
  return props.stats.swapTotal - props.stats.swapFree
})

const swapUsedPercent = computed(() => {
  if (!props.stats) return 0
  return (swapUsed.value / props.stats.swapTotal) * 100
})
</script>

<template>
  <LoaderBlock v-if="!stats" />
  <div v-else class="memory-usage-wrapper">
    <div class="stat">
      <span>Mem</span>
      <ProgressBar :value="stats.usedPercent">
        <template #left>
          <div class="used">{{ formatBytes(stats.used) }}</div>
        </template>
        <template #right>
          <div class="total">{{ formatBytes(stats.total) }}</div>
        </template>
      </ProgressBar>
    </div>
    <div class="stat">
      <span>Swp</span>
      <ProgressBar :value="swapUsedPercent">
        <template #left>
          <div class="used">{{ formatBytes(swapUsed) }}</div>
        </template>
        <template #right>
          <div class="total">{{ formatBytes(stats.swapTotal) }}</div>
        </template>
      </ProgressBar>
    </div>
  </div>
</template>

<style scoped>
.loader-block,
.memory-usage-wrapper {
  max-height: 48px;
}

.memory-usage-wrapper {
  width: 100%;
  height: 100%;
}

.stat {
  width: 100%;
  height: 100%;
}
</style>
