<script setup lang="ts">
import type { DockerContainerAction, DockerContainerSummary } from '@/api/docker/docker.ts'
import ContainerRow from './ContainerRow.vue'
import { computed, ref } from 'vue'
import StatusIndicator from '../StatusIndicator.vue'
import ButtonCollapse from '../ButtonCollapse.vue'

const props = defineProps<{
  project: string
  containers: DockerContainerSummary[]
  pendingIds: Set<string>
}>()

const emit = defineEmits<{
  (e: 'action', action: DockerContainerAction, ids: string[]): void
}>()

const collapsed = ref(props.containers.length > 1)

const indicatorState = computed(() => {
  const allRunning = props.containers.every((container) => container.state === 'running')
  if (allRunning) {
    return 'green'
  }

  const allExited = props.containers.every((container) =>
    ['exited', 'dead', 'removing', 'created'].includes(container.state),
  )
  if (allExited) {
    return 'red'
  }

  return 'yellow'
})
const anyRunning = computed(() => props.containers.some((c) => c.state === 'running'))
const pending = computed(() => props.containers.some((c) => props.pendingIds.has(c.id)))
const runningCount = computed(() => props.containers.filter((c) => c.state === 'running').length)

function action(action: DockerContainerAction) {
  emit(
    'action',
    action,
    props.containers.map((c) => c.id),
  )
}
</script>

<template>
  <tbody>
    <tr class="project">
      <td><ButtonCollapse :collapsed="collapsed" @click="collapsed = !collapsed" /></td>
      <td><StatusIndicator :state="indicatorState" /></td>
      <td>
        <strong>{{ project }}</strong>
      </td>
      <td></td>
      <td class="muted">{{ runningCount }}/{{ containers.length }} running</td>
      <td></td>
      <td></td>
      <td>
        <div class="actions">
          <button v-if="anyRunning" :disabled="pending" @click="action('stop')">Stop</button>
          <button v-else :disabled="pending" @click="action('start')">Start</button>
          <button class="secondary" :disabled="pending" @click="action('restart')">Restart</button>
          <button class="danger" :disabled="pending" @click="action('remove')">Remove</button>
        </div>
      </td>
    </tr>
    <template v-if="!collapsed">
      <ContainerRow
        v-for="container in containers"
        :key="container.id"
        :container="container"
        :pending="pendingIds.has(container.id)"
        nested
        @action="(action, ids) => emit('action', action, ids)"
      />
    </template>
  </tbody>
</template>
