import { onMounted, onUnmounted, ref, type Ref } from 'vue'
import type { ApiErrorResponse } from '@/api/client'

export function useInterval(callback: () => void, delay: number, immediate: boolean = false) {
  if (immediate) {
    callback()
  }

  let intervalId: number | undefined

  const start = () => {
    if (intervalId === undefined) {
      intervalId = window.setInterval(callback, delay)
    }
  }

  const stop = () => {
    if (intervalId !== undefined) {
      clearInterval(intervalId)
      intervalId = undefined
    }
  }

  onMounted(start)
  onUnmounted(stop)

  return { start, stop }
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
