<script setup lang="ts">
import RowActions from '@/components/RowActions.vue'
import CpuCell from './CpuCell.vue'
import type { DockerContainerAction, DockerContainerSummary } from '@/api/docker/docker.ts'
import { computed } from 'vue'
import StatusIndicator from '../StatusIndicator.vue'
import { formatRelativeTime } from '@/utils/time'

const props = defineProps<{
  container: DockerContainerSummary
  /** Whether the row is inside a compose project */
  nested?: boolean
  pending?: boolean
}>()

const emit = defineEmits<{
  (e: 'action', action: DockerContainerAction, ids: string[]): void
}>()

const name = computed(() => {
  return (
    props.container.labels?.['com.docker.compose.service'] || props.container.names[0]?.slice(1)
  )
})
const indicatorState = computed(() => {
  switch (props.container.state) {
    case 'running':
      return 'green'
    case 'exited':
      return 'gray'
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
const running = computed(() => ['running', 'restarting', 'paused'].includes(props.container.state))

/** Published ports, without duplicates for IPv4 and IPv6 */
const ports = computed(() => {
  const published = new Map<string, { label: string; href: string }>()
  for (const port of props.container.ports) {
    if (!port.publicPort) continue
    const label = `${port.publicPort} → ${port.privatePort}${port.type === 'tcp' ? '' : '/' + port.type}`
    published.set(label, { label, href: `//${window.location.hostname}:${port.publicPort}` })
  }
  return [...published.values()]
})

function action(action: DockerContainerAction) {
  emit('action', action, [props.container.id])
}
</script>

<template>
  <tr>
    <td></td>
    <td></td>
    <td :class="{ nested }">
      <RouterLink :to="`/docker/containers/${container.id}`">{{ name }}</RouterLink>
    </td>
    <td>
      <RouterLink :to="`/docker/images/${container.imageId}`">{{ container.image }}</RouterLink>
    </td>
    <td :class="container.state === 'running' ? 'good' : 'muted'">
      <StatusIndicator :state="indicatorState" :tooltip="container.state" />{{ container.status }}
    </td>
    <CpuCell :ids="[container.id]" />
    <td>
      <a v-for="port in ports" :key="port.label" class="port" :href="port.href" target="_blank">{{
        port.label
      }}</a>
    </td>
    <td class="muted">{{ formatRelativeTime(container.created) }}</td>
    <td>
      <RowActions
        inline
        :label="name || container.id"
        :properties="[
          ['Status', container.status],
          ['Image', container.image],
          ['Ports', ports.map((p) => p.label)],
          ['Created', formatRelativeTime(container.created)],
        ]"
      >
        <button v-if="running" :disabled="pending" @click="action('stop')">Stop</button>
        <button v-else :disabled="pending" @click="action('start')">Start</button>
        <button class="secondary" :disabled="pending" @click="action('restart')">Restart</button>
        <button class="danger" :disabled="pending" @click="action('remove')">Remove</button>
      </RowActions>
    </td>
  </tr>
</template>

<style scoped>
.nested {
  position: relative;
}
.nested:before {
  content: '';
  position: absolute;
  left: -10px;
  top: -1px;
  height: 50%;
  width: 11px;
  border-left: var(--border);
  border-bottom: var(--border);
}
tr:not(:last-child) .nested:after {
  content: '';
  position: absolute;
  left: -10px;
  top: 48%;
  height: 54%;
  border-left: var(--border);
}
td:nth-child(4) a,
.port {
  color: inherit;
  font-family: var(--monospace-font);
  overflow-wrap: anywhere;
}

.port {
  display: block;
  white-space: nowrap;
}
</style>
