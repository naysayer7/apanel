<script setup lang="ts">
import { getDockerContainersSummary, type DockerContainersSummaryResponse } from '@/api/docker'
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
  <table>
    <thead>
      <tr>
        <th>Container</th>
        <th>State</th>
        <th>Image</th>
        <th>Status</th>
      </tr>
    </thead>
    <tbody>
      <tr v-for="stat in dockerStats" :key="stat.id">
        <td>{{ stat.names[0] }}</td>
        <td>{{ stat.state }}</td>
        <td>{{ stat.image }}</td>
        <td>{{ stat.status }}</td>
      </tr>
    </tbody>
  </table>
</template>
