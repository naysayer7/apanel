<script setup lang="ts">
import {
  startDockerContainer,
  stopDockerContainer,
  type DockerContainerSummary,
} from '@/api/docker/docker.ts'
import { computed } from 'vue'
import StatusIndicator from '../StatusIndicator.vue'

const props = defineProps<{
  container: DockerContainerSummary
}>()

const name = computed(() => {
  return props.container.labels?.['com.docker.compose.service'] || props.container.names[0]?.slice(1)
})
const indicatorState = computed(() => {
  switch (props.container.state) {
    case 'running':
      return 'green'
    case 'exited':
      return 'red'
    case 'paused':
      return 'blue'
    case 'restarting':
      return 'yellow'
    case 'dead':
      return 'gray'
    default:
      return 'red'
  }
})

function startContainer() {
  const containerId = props.container.id
  startDockerContainer(containerId)
}

function stopContainer() {
  const containerId = props.container.id
  stopDockerContainer(containerId)
}
</script>

<template>
  <div class="container-row">
    <StatusIndicator :state="indicatorState" :tooltip="container.state" />
    <div>{{ name }}</div>
    <div>
      <button @click="startContainer">Start</button>
      <button @click="stopContainer">Stop</button>
    </div>
  </div>
</template>

<style scoped>
.container-row {
  display: grid;
  grid-template-columns: 24px 1fr 1fr;
  gap: 8px;
  align-items: center;
  padding: 4px 0;

  column-span: all;
}
</style>
