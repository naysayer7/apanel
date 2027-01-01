<script setup lang="ts">
import { mobile } from '@/utils/mobile'
import RowActions from '@/components/RowActions.vue'
import CpuCell from './CpuCell.vue'
import type { DockerContainerAction, DockerContainerSummary } from '@/api/docker/docker.ts'
import ContainerRow from './ContainerRow.vue'
import { computed, ref } from 'vue'
import StatusIndicator from '../StatusIndicator.vue'
import ButtonCollapse from '../ButtonCollapse.vue'

const props = defineProps<{
  project: string
  partial: boolean
  containers: DockerContainerSummary[]
  pendingIds: Set<string>
}>()

const emit = defineEmits<{
  (e: 'action', action: DockerContainerAction, ids: string[]): void
}>()

const collapsed = ref(!mobile.value)

function measureRows(element: Element) {
  const rows = element as HTMLElement
  rows.style.setProperty('--rows-height', rows.scrollHeight + 'px')
}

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
    <tr class="project" @click="collapsed = !collapsed">
      <td><ButtonCollapse :collapsed="collapsed" /></td>
      <td><StatusIndicator :state="indicatorState" /></td>
      <td>
        <strong>{{ project }}</strong>
        <small v-if="partial" class="muted">
          · Only {{ containers.length }} matching containers</small
        >
      </td>
      <td></td>
      <td class="muted">{{ runningCount }}/{{ containers.length }} running</td>
      <CpuCell :ids="containers.filter((c) => c.state === 'running').map((c) => c.id)" />
      <td></td>
      <td></td>
      <td @click.stop>
        <RowActions
          inline
          :label="project"
          :properties="[
            ['Containers', containers.map((c) => c.names[0] || c.id)],
            ['Running', runningCount],
          ]"
        >
          <button v-if="anyRunning" :disabled="pending" @click="action('stop')">Stop</button>
          <button v-else :disabled="pending" @click="action('start')">Start</button>
          <button class="secondary" :disabled="pending" @click="action('restart')">Restart</button>
          <button class="danger" :disabled="pending" @click="action('remove')">Remove</button>
        </RowActions>
      </td>
    </tr>
  </tbody>
  <Transition name="rows" @enter="measureRows" @before-leave="measureRows">
    <tbody v-if="!collapsed">
      <ContainerRow
        v-for="container in containers"
        :key="container.id"
        :container="container"
        :pending="pendingIds.has(container.id)"
        nested
        @action="(action, ids) => emit('action', action, ids)"
      />
    </tbody>
  </Transition>
</template>

<style scoped>
tr.project {
  background: color-mix(in srgb, var(--border-color) 45%, var(--bg-color));
  cursor: pointer;
}
.project td:last-child {
  cursor: auto;
}
.rows-enter-active,
.rows-leave-active {
  overflow: clip;
  pointer-events: none;
  max-height: var(--rows-height);
  transition:
    max-height var(--transition-duration) ease-in-out,
    opacity var(--transition-duration) ease-in-out;
}
.rows-enter-from,
.rows-leave-to {
  max-height: 0;
  opacity: 0;
}
strong {
  font-size: 13px;
  font-weight: 600;
}
</style>
