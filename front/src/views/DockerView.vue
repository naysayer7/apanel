<script setup lang="ts">
import { getDockerContainersSummary, type DockerContainersSummaryResponse } from '@/api/docker'
import ContainersTable from '@/components/containers-table/ContainersTable.vue'
import { useInterval } from '@/utils/hooks'
import { ref } from 'vue'

const dockerStats = ref<DockerContainersSummaryResponse | undefined>()

useInterval(
  async () => {
    dockerStats.value = await getDockerContainersSummary()
  },
  500,
  true,
)
</script>

<template>
  <div>
    <h2>Containers</h2>
    <div>
      <ContainersTable :dockerSummaries="dockerStats" />
    </div>
  </div>
</template>
