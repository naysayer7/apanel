import { ref, onMounted, onUnmounted } from 'vue'
import { defineStore } from 'pinia'
import {
  getDockerContainersSummary,
  type DockerContainersSummaryResponse,
} from '@/api/docker/docker'
import type { Message } from '@/api/docker/events'

export const useDockerContainersStore = defineStore('docker-container-summ', () => {
  let webSocket: WebSocket | null = null
  let users = 0
  const dockerStats = ref<DockerContainersSummaryResponse | undefined>()
  let refreshing = false

  const subscribe = () => {
    users++
    console.log('Docker store users', users)
    if (users === 1) connectWebSocket()
  }

  const unsubscribe = () => {
    users = Math.max(0, users - 1)
    console.log('Docker store users', users)
    if (users === 0) disconnectWebSocket()
  }

  const refreshContainers = async () => {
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

  const connectWebSocket = () => {
    if (
      webSocket &&
      (webSocket.readyState === WebSocket.OPEN || webSocket.readyState === WebSocket.CONNECTING)
    ) {
      return
    }

    const ws = new WebSocket('/api/docker/events')
    webSocket = ws

    ws.addEventListener('open', async () => {
      console.log('WebSocket connection established')
      await refreshContainers()
    })

    ws.addEventListener('error', (error) => {
      console.error('WebSocket error:', error)
    })

    ws.addEventListener('close', () => {
      console.log('WebSocket connection closed')
      if (webSocket === ws) webSocket = null
    })

    ws.addEventListener('message', (event) => {
      const message = JSON.parse(event.data)
      console.log('Handling container event:', message)
      handleEvent(message)
    })
  }

  const disconnectWebSocket = () => {
    webSocket?.close()
    webSocket = null
    dockerStats.value = undefined
  }

  const handleEvent = async (message: Message) => {
    if (!dockerStats.value) return

    switch (message.type) {
      case 'container':
        if (handleContainerEvent(message)) return
        break
      default:
        console.warn(`Unknown Docker event type: "${message.type}"`)
    }

    console.log('Refreshing Docker containers summary due to unhandled event')
    // Unhandled event, refresh whole summary
    //await refreshContainers()
  }

  function handleContainerEvent(message: Message): boolean {
    if (message.type !== 'container' || !dockerStats.value) return false
    const { action, actor } = message
    const containerId = actor.id
    if (!dockerStats.value[containerId]) {
      console.warn(`Container with ID "${containerId}" not found in summary`)
      return false
    }

    switch (action) {
      case 'start':
        dockerStats.value[containerId].state = 'running'
        break
      case 'stop':
      case 'die':
        dockerStats.value[containerId].state = 'exited'
        break
      case 'cleanup':
        // Podman sends a cleanup event when a container is stopped
      case 'init':
        // Podman sends an init event when a container is started

        // Ignore them for now
        break
      default:
        console.warn('Unknown container action:', action)
        return false
    }

    return true
  }

  return { stats: dockerStats, subscribe, unsubscribe }
})

/** Use the store from a component: the WebSocket stays open while at least one component is mounted. */
export function useDockerContainers() {
  const store = useDockerContainersStore()
  onMounted(store.subscribe)
  onUnmounted(store.unsubscribe)
  return store
}
