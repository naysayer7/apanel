import { ref, onMounted, onUnmounted, computed } from 'vue'
import { defineStore } from 'pinia'
import { getDockerContainersSummary, type DockerContainerSummary } from '@/api/docker/docker'
import { subscribeDockerEvents, type Message } from '@/api/docker/events'
import type { ApiErrorResponse } from '@/api/client'

/** Compose project key of containers that don't belong to a project */
export const NO_PROJECT = ''

const REFRESH_DEBOUNCE = 300

export const useDockerContainersStore = defineStore('docker-containers', () => {
  let users = 0
  let unsubscribeEvents: (() => void) | undefined
  let refreshTimeout: number | undefined
  const containers = ref<Record<string, DockerContainerSummary> | undefined>()
  const error = ref<ApiErrorResponse>()

  /** Container IDs by compose project, sorted by name */
  const composeMap = computed(() => {
    const map = new Map<string, string[]>()
    const sorted = Object.values(containers.value || {}).sort((a, b) =>
      (a.names[0] ?? '').localeCompare(b.names[0] ?? ''),
    )
    for (const container of sorted) {
      const project = container.labels?.['com.docker.compose.project'] || NO_PROJECT
      if (!map.has(project)) {
        map.set(project, [])
      }
      map.get(project)!.push(container.id)
    }
    return map
  })

  const subscribe = () => {
    users++
    if (users === 1) {
      refreshContainers()
      unsubscribeEvents = subscribeDockerEvents(handleEvent)
    }
  }

  const unsubscribe = () => {
    users = Math.max(0, users - 1)
    if (users === 0) {
      clearTimeout(refreshTimeout)
      unsubscribeEvents?.()
      unsubscribeEvents = undefined
      containers.value = undefined
    }
  }

  const refreshContainers = async () => {
    try {
      containers.value = await getDockerContainersSummary()
      error.value = undefined
    } catch (e) {
      error.value = e as ApiErrorResponse
    }
  }

  // The server refreshes its container list before sending a container event, so
  // the whole list is fetched again instead of patching it: actions differ between
  // Docker and Podman (e.g. Podman sends "die" and "cleanup" but no "stop").
  const handleEvent = (message: Message) => {
    const relevant =
      (message.type === 'container' && !message.action.startsWith('exec_')) ||
      message.type === 'daemon'
    if (!relevant) return
    clearTimeout(refreshTimeout)
    refreshTimeout = window.setTimeout(refreshContainers, REFRESH_DEBOUNCE)
  }

  return { containers, composeMap, error, subscribe, unsubscribe, refreshContainers }
})

/** Use the store from a component: the WebSocket stays open while at least one component is mounted. */
export function useDockerContainers() {
  const store = useDockerContainersStore()
  onMounted(store.subscribe)
  onUnmounted(store.unsubscribe)
  return store
}
