<script setup lang="ts">
import type { DockerContainerAction, DockerContainerSummary } from '@/api/docker/docker.ts'
import { computed } from 'vue'
import StatusIndicator from '../StatusIndicator.vue'
import { formatRelativeTime } from '@/utils/docker'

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
const running = computed(() => ['running', 'restarting', 'paused'].includes(props.container.state))

/** Published ports, without duplicates for IPv4 and IPv6 */
const ports = computed(() => {
  const published = new Map<string, { label: string; href: string }>()
  for (const port of props.container.ports) {
    if (!port.publicPort) continue
    const label = `${port.publicPort}:${port.privatePort}/${port.type}`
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
    <td><StatusIndicator :state="indicatorState" :tooltip="container.state" /></td>
    <td :class="{ nested }">
      <RouterLink :to="`/docker/containers/${container.id}`">{{ name }}</RouterLink>
    </td>
    <td>
      <RouterLink :to="`/docker/images/${container.imageId}`">{{ container.image }}</RouterLink>
    </td>
    <td class="muted">{{ container.status }}</td>
    <td>
      <a
        v-for="port in ports"
        :key="port.label"
        class="port"
        :href="port.href"
        target="_blank"
        >{{ port.label }}</a
      >
    </td>
    <td class="muted">{{ formatRelativeTime(container.created) }}</td>
    <td>
      <div class="actions">
        <button v-if="running" :disabled="pending" @click="action('stop')">Stop</button>
        <button v-else :disabled="pending" @click="action('start')">Start</button>
        <button class="secondary" :disabled="pending" @click="action('restart')">Restart</button>
        <button class="danger" :disabled="pending" @click="action('remove')">Remove</button>
      </div>
    </td>
  </tr>
</template>

<style scoped>
.nested {
  padding-left: 24px;
}

.port {
  display: block;
  white-space: nowrap;
}
</style>
