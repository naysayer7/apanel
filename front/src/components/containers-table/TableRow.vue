<script setup lang="ts">
import {
  startDockerContainer,
  stopDockerContainer,
  type DockerContainerSummary,
} from '@/api/docker/docker.ts'
import { computed } from 'vue'
import StatusIndicator from '../StatusIndicator.vue'

const props = defineProps<{
  summary: DockerContainerSummary
}>()

const name = computed(() => {
  if (
    props.summary.labels &&
    props.summary.labels['com.docker.compose.project'] &&
    props.summary.labels['com.docker.compose.service']
  ) {
    const project = props.summary.labels['com.docker.compose.project']
    const service = props.summary.labels['com.docker.compose.service']
    return `[${project}] ${service}`
  }

  return props.summary.names[0]?.slice(1)
})
const indicatorState = computed(() => {
  switch (props.summary.state) {
    case 'running':
      return 'running'
    case 'exited':
      return 'exited'
    case 'paused':
      return 'paused'
    case 'restarting':
      return 'restarting'
    case 'dead':
      return 'dead'
    default:
      return 'exited'
  }
})

function startContainer() {
  const containerId = props.summary.id
  startDockerContainer(containerId)
}

function stopContainer() {
  const containerId = props.summary.id
  stopDockerContainer(containerId)
}
</script>

<template>
  <tr>
    <td><StatusIndicator :state="indicatorState" /></td>
    <td>{{ name }}</td>
    <td>
      <button @click="startContainer">Start</button>
      <button @click="stopContainer">Stop</button>
    </td>
  </tr>
</template>
