import { onMounted, onUnmounted } from 'vue'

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
