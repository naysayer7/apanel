<script setup lang="ts">
import { type DockerContainerSummary } from '@/api/docker/docker.ts'
import ContainerRow from './ContainerRow.vue'
import { computed, ref } from 'vue'
import StatusIndicator from '../StatusIndicator.vue'
import ButtonCollapse from '../ButtonCollapse.vue';
import TransitionCollapse from '../TransitionCollapse.vue';

const props = defineProps<{
  project: string
  containers: DockerContainerSummary[]
}>()

const collapsed = ref(props.containers.length > 1)

const indicatorState = computed(() => {
  const allRunning = props.containers.every((container) => container.state === 'running')
  if (allRunning) {
    return 'green'
  }

  const allExited = props.containers.every((container) =>
    ['exited', 'dead', 'removing'].includes(container.state),
  )
  if (allExited) {
    return 'red'
  }

  return 'yellow'
})
</script>

<template>
  <tr>
    <td><ButtonCollapse :collapsed="collapsed" @click="collapsed = !collapsed" /></td>
    <td><StatusIndicator :state="indicatorState" /></td>
    <td>{{ project }}</td>
    <td></td>
  </tr>
  <TransitionCollapse>
    <div v-show="!collapsed" class="containers">
      <ContainerRow
        v-for="container in containers"
        :key="container.id"
        :container="container"
      />
    </div>
  </TransitionCollapse>
</template>

<style scoped>
.containers {
  column-span: all;
}
</style>
