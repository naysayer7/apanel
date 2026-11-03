import { onMounted, onUnmounted, ref, shallowRef, type Ref } from 'vue'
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

/** Runs API calls, keeping track of whether one is in progress and of the last error. */
export function useAction(error: Ref<ApiErrorResponse | undefined> = ref()) {
  const pending = ref(false)

  const run = async <T>(action: () => Promise<T>): Promise<T | undefined> => {
    pending.value = true
    error.value = undefined
    try {
      return await action()
    } catch (e) {
      error.value = e as ApiErrorResponse
    } finally {
      pending.value = false
    }
  }

  return { pending, error, run }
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

const relativeTimeFormat = new Intl.RelativeTimeFormat(undefined, { numeric: 'auto' })
const relativeTimeUnits: [Intl.RelativeTimeFormatUnit, number][] = [
  ['year', 365 * 24 * 3600],
  ['month', 30 * 24 * 3600],
  ['week', 7 * 24 * 3600],
  ['day', 24 * 3600],
  ['hour', 3600],
  ['minute', 60],
  ['second', 1],
]

/** Formats a date as "3 weeks ago". Numbers are Unix timestamps in seconds. */
export function formatRelativeTime(date: number | string): string {
  const time = typeof date === 'number' ? date * 1000 : Date.parse(date)
  if (!time || time <= 0) return '-'
  const seconds = (time - Date.now()) / 1000
  for (const [unit, unitSeconds] of relativeTimeUnits) {
    if (Math.abs(seconds) >= unitSeconds || unit === 'second') {
      return relativeTimeFormat.format(Math.round(seconds / unitSeconds), unit)
    }
  }
  return '-'
}

/** Formats a date as a full local date and time. Numbers are Unix timestamps in seconds. */
export function formatDate(date: number | string): string {
  const time = typeof date === 'number' ? date * 1000 : Date.parse(date)
  if (!time || time <= 0) return '-'
  return new Date(time).toLocaleString()
}
