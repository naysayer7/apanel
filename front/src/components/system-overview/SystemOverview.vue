<script setup lang="ts">
import { getSystemStats, type MemoryStats } from '@/api/system-stats'
import CpuUsage from '@/components/cpu-usage/CpuUsage.vue'
import HostInfo from '@/components/host-info/HostInfo.vue'
import MemoryUsage from '@/components/MemoryUsage.vue'
import { useInterval } from '@/utils/hooks'
import { ref } from 'vue'

defineProps<{ compact: boolean }>()

const cpuUsage = ref<number[] | undefined>(undefined)
const memoryStats = ref<MemoryStats | undefined>(undefined)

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
  <div class="system-overview" :class="{ compact }">
    <HostInfo v-if="!compact" />
    <CpuUsage :compact="compact" :cpuUsage="cpuUsage" />
    <MemoryUsage :compact="compact" :stats="memoryStats" />
  </div>
</template>

<style scoped>
.system-overview {
  display: grid;
  grid-template-columns: 260px 1fr minmax(240px, 26.4%);
  gap: 8px;
  margin-bottom: 10px;
}
section {
  padding: 8px 10px;
  background: var(--bg-color);
  border: var(--border);
  border-radius: 2px;
  min-height: 126px;
}
@media (max-width: 1080px) {
  .system-overview {
    grid-template-columns: 1fr 1fr;
  }
  section:nth-child(2) {
    grid-column: 1/-1;
    grid-row: 2;
  }
}
@media (max-width: 620px) {
  .system-overview {
    display: flex;
    flex-direction: column;
  }
}
@media (max-width: 700px) {
  .system-overview {
    display: flex;
    flex-direction: column;
    gap: 12px;
  }
  section {
    padding: 12px;
  }
  .system-overview.compact {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 0;
    border: var(--border);
    background: var(--bg-color);
    border-radius: 2px;
    min-height: 106px;
    align-items: center;
  }
  .compact section {
    min-height: 0;
    border: none;
    padding: 0 clamp(6px, 2.7vw, 12px);
    grid-row: auto;
    grid-column: auto;
  }
  .compact section + section {
    border-left: var(--border);
  }
}
</style>
