import { onMounted, onUnmounted, ref, shallowRef } from 'vue'
import type { ApiErrorResponse } from '@/api/client'
import { subscribeDockerEvents, type Message, type Type } from '@/api/docker/events'

const REFRESH_DEBOUNCE = 300

/**
 * Fetches a Docker resource while the component is mounted and fetches it again
 * when an event of one of the given types arrives.
 */
export function useDockerResource<T>(fetch: () => Promise<T>, eventTypes: Type[]) {
  const data = shallowRef<T>()
  const error = ref<ApiErrorResponse>()
  let refreshTimeout: number | undefined
  let unsubscribe: (() => void) | undefined

  const refresh = async () => {
    try {
      data.value = await fetch()
      error.value = undefined
    } catch (e) {
      error.value = e as ApiErrorResponse
    }
  }

  // Events come in bursts (e.g. a prune emits one per removed object), so refreshes are debounced
  const onEvent = (message: Message) => {
    if (message.action.startsWith('exec_')) return
    if (message.type !== 'daemon' && !eventTypes.includes(message.type)) return
    clearTimeout(refreshTimeout)
    refreshTimeout = window.setTimeout(refresh, REFRESH_DEBOUNCE)
  }

  onMounted(() => {
    refresh()
    unsubscribe = subscribeDockerEvents(onEvent)
  })
  onUnmounted(() => {
    clearTimeout(refreshTimeout)
    unsubscribe?.()
  })

  return { data, error, refresh }
}

export function shortId(id: string): string {
  return id.replace(/^sha256:/, '').slice(0, 12)
}

/** Splits an image reference into repository and tag, e.g. "docker.io/library/nginx:latest". */
export function splitImageRef(ref: string): [repository: string, tag: string] {
  const colon = ref.lastIndexOf(':')
  // A colon before the last slash belongs to a registry port, not to a tag
  if (colon === -1 || colon < ref.lastIndexOf('/')) return [ref, '']
  return [ref.slice(0, colon), ref.slice(colon + 1)]
}
