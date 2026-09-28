<script setup lang="ts">
import {
  getDockerContainersSummary,
  type DockerContainersSummaryResponse,
} from '@/api/docker/docker'
import type { Message } from '@/api/docker/events'
import ContainersTable from '@/components/containers-table/ContainersTable.vue'
import { onMounted, onUnmounted, ref } from 'vue'

const dockerStats = ref<DockerContainersSummaryResponse | undefined>()
let ws: WebSocket | null = null
let refreshing = false

onMounted(() => {
  ws = new WebSocket('/api/docker/events')

  ws.addEventListener('open', async () => {
    console.log('WebSocket connection established')
    await refreshContainers()
  })

  ws.addEventListener('error', (error) => {
    console.error('WebSocket error:', error)
  })

  ws.addEventListener('close', () => {
    console.log('WebSocket connection closed')
  })

  ws.addEventListener('message', (event) => {
    const message = JSON.parse(event.data)
    console.log('Handling container event:', message)
    handleEvent(message)
  })
})

onUnmounted(() => {
  if (ws) {
    ws.close()
    ws = null
  }
})

async function handleEvent(message: Message) {
  if (!dockerStats.value) return

  switch (message.type) {
    case 'container':
      if (handleContainerEvent(message)) return
    default:
      console.warn('Unknown Docker event type:', message.type)
  }

  console.log('Refreshing Docker containers summary due to unhandled event')
  // Unhandled event, refresh whole summary
  await refreshContainers()
}

function handleContainerEvent(message: Message): boolean {
  if (message.type !== 'container' || !dockerStats.value) return false
  const { action, actor } = message
  const containerId = actor.id

  switch (action) {
    case 'start':
      dockerStats.value[containerId]!.state = 'running'
      break
    case 'stop':
      dockerStats.value[containerId]!.state = 'exited'
      break
    case 'die':
      dockerStats.value[containerId]!.state = 'restarting'
      break
    default:
      console.warn('Unknown container action:', action)
      return false
  }

  return true
}

async function refreshContainers() {
  if (refreshing) {
    console.log('Refresh already in progress, skipping')
    return
  }
  dockerStats.value = undefined
  refreshing = true
  try {
    dockerStats.value = await getDockerContainersSummary()
  } catch (error) {
    console.error('Error refreshing Docker containers summary:', error)
  } finally {
    refreshing = false
  }
}
</script>

<template>
  <div>
    <h2>Containers</h2>
    <div>
      <ContainersTable :dockerSummaries="dockerStats" />
    </div>
  </div>
</template>
