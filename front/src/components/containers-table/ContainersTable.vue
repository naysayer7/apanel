<script setup lang="ts">
import LoaderBlock from '../LoaderBlock.vue'
import ProjectRow from './ProjectRow.vue'
import { useDockerContainers } from '@/stores/docker-containers'

const dockerStore = useDockerContainers()
</script>

<template>
  <div v-if="dockerStore.containers" class="containers-table">
    <ProjectRow
      v-for="[project, containerIds] in dockerStore.composeMap.entries()"
      :key="project"
      :project="project"
      :containers="containerIds.map((id) => dockerStore.containers![id]!)"
    />
  </div>
  <LoaderBlock v-else message="Loading containers..." />
</template>

<style scoped>
.containers-table {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
</style>
