<script setup lang="ts">
import { getDockerStat, type DockerStatsResponse } from '@/api/docker'
import { useInterval } from '@/utils/hooks'
import { ref } from 'vue'

const dockerStats = ref<DockerStatsResponse | undefined>()

useInterval(
  async () => {
    dockerStats.value = await getDockerStat()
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
        <th>Running</th>
        <th>Image</th>
        <th>Status</th>
      </tr>
    </thead>
    <tbody>
      <tr v-for="stat in dockerStats" :key="stat.containerID">
        <td>{{ stat.name }}</td>
        <td>{{ stat.running }}</td>
        <td>{{ stat.status }}</td>
        <td>{{ stat.image }}</td>
      </tr>
    </tbody>
  </table>
</template>
