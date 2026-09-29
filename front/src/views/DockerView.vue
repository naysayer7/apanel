<script setup lang="ts">
import ContainersTable from '@/components/containers-table/ContainersTable.vue'
import { useDockerContainers } from '@/stores/docker-containers'

const dockerStore = useDockerContainers()
</script>

<template>
  <div>
    <h2>Containers</h2>
    <div>
      <ContainersTable :dockerSummaries="dockerStore.stats" />
    </div>
  </div>
</template>
