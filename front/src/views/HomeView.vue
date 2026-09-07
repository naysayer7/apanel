<script setup lang="ts">
import { getSystemStats, type MemoryStats } from '@/api/system-stats'
import CpuUsage from '@/components/cpu-usage/CpuUsage.vue'
import MemoryUsage from '@/components/MemoryUsage.vue'
import { useInterval } from '@/utils/hooks'
import { ref } from 'vue'

const cpuUsage = ref<number[] | undefined>(undefined)
const memoryStats = ref<MemoryStats | undefined>(undefined)

useInterval(async () => {
  const stats = await getSystemStats()
  console.log('System Stats:', stats)
  cpuUsage.value = stats.cpuUsage
  memoryStats.value = stats.memoryStats
}, 500)
</script>

<template>
  <div class="home-wrapper">
    <CpuUsage :cpuUsage="cpuUsage" />
    <MemoryUsage :stats="memoryStats" />
  </div>
</template>

<style scoped>
.home-wrapper {
  display: flex;
  flex-direction: column;
  gap: 16px;
}
</style>
