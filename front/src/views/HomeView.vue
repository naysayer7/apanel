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

  const ws = new WebSocket('/api/docker/ws')
  ws.addEventListener('message', (event) => {
    const data = JSON.parse(event.data)
    if (data.type === 'hostInfo') {
      hostInfo.value = data.payload
    }
  })

  ws.addEventListener('open', () => {
    console.log('WebSocket connection established')
  })

  ws.addEventListener('error', (error) => {
    console.error('WebSocket error:', error)
  })

  ws.addEventListener('message', (event) => {
    console.log('WebSocket message received:', event.data)
  })

  ws.addEventListener('close', () => {
    console.log('WebSocket connection closed')
  })
})

useInterval(
  async () => {
    const stats = await getSystemStats()
    cpuUsage.value = stats.cpuUsage
    memoryStats.value = stats.memoryStats
  },
  500,
  true,
)
</script>

<template>
  <div class="home-wrapper">
    <HostInfo :info="hostInfo" />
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
