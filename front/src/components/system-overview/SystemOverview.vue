<script setup lang="ts">
import { getHostInfo, type HostInfoResponse } from '@/api/host-info'
import { getSystemStats, type MemoryStats } from '@/api/system-stats'
import CpuUsage from '@/components/cpu-usage/CpuUsage.vue'
import HostInfo from '@/components/host-info/HostInfo.vue'
import MemoryUsage from '@/components/MemoryUsage.vue'
import { useInterval } from '@/utils/hooks'
import { onMounted, ref } from 'vue'

const cpuUsage = ref<number[] | undefined>(undefined)
const memoryStats = ref<MemoryStats | undefined>(undefined)
const hostInfo = ref<HostInfoResponse | undefined>(undefined)

onMounted(async () => {
  hostInfo.value = undefined
  hostInfo.value = await getHostInfo()
})

useInterval(
  async () => {
    try {
      const stats = await getSystemStats()
      cpuUsage.value = stats.cpuUsage
      memoryStats.value = stats.memoryStats
    } catch {
      // Keeps the last values, the page shows the error of its own requests
    }
  },
  500,
  true,
)
</script>

<template>
  <div class="system-overview">
    <HostInfo :info="hostInfo" />
    <CpuUsage :cpuUsage="cpuUsage" />
    <MemoryUsage :stats="memoryStats" />
  </div>
</template>

<style scoped>
.system-overview {
  display: flex;
  flex-direction: column;
  gap: 16px;
}
</style>
