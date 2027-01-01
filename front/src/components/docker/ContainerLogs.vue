<script setup lang="ts">
import { nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { containerLogsDownloadUrl, getContainerLogs, type LogStream } from '@/api/docker/docker'
import type { ApiErrorResponse } from '@/api/client'
import { formatBytes } from '@/utils/string'
import ErrorMessage from '../ErrorMessage.vue'

const props = defineProps<{ id: string; running: boolean; tty: boolean }>()
const source = ref<LogStream>('all')
const lines = ref(500)
const follow = ref(true)
const reload = ref(0)
const state = ref<'loading' | 'live' | 'reconnecting' | 'idle'>('loading')
const error = ref<ApiErrorResponse>()
const output = ref<HTMLElement>()
const text = ref('')
const fileSize = ref<number>()
const truncated = ref(false)
let pinned = true

function updatePinned() {
  const el = output.value
  if (el) pinned = el.scrollHeight - el.scrollTop - el.clientHeight < 40
}

function scrollToEnd() {
  if (pinned && output.value) output.value.scrollTop = output.value.scrollHeight
}

const resize = new ResizeObserver(scrollToEnd)
onMounted(() => resize.observe(output.value!))
onUnmounted(() => resize.disconnect())

// Also bound the preview when a program writes very long lines without newlines.
const maxChars = 1024 * 1024

function tail(value: string, count: number) {
  let index = value.endsWith('\n') ? value.length - 1 : value.length
  while (count-- > 0) {
    if (index <= 0) return value
    index = value.lastIndexOf('\n', index - 1)
  }
  return value.slice(index + 1)
}

watch(
  [() => props.id, () => props.running, source, lines, follow, reload],
  async (_, __, onCleanup) => {
    const controller = new AbortController()
    const { signal } = controller
    const live = props.running && follow.value
    let retry: number | undefined
    let flushTimer: number | undefined
    let pending = ''
    onCleanup(() => {
      controller.abort()
      clearTimeout(retry)
      clearTimeout(flushTimer)
    })

    function flush() {
      clearTimeout(flushTimer)
      flushTimer = undefined
      if (!pending || signal.aborted) return
      const value = tail(text.value + pending, lines.value)
      pending = ''
      if (value.length > maxChars) truncated.value = true
      text.value = value.slice(-maxChars)
      nextTick(scrollToEnd)
    }

    state.value = 'loading'
    error.value = undefined
    try {
      // Read history and new output in one request. On reconnect the fresh tail replaces it.
      const { stream, fileSize: size } = await getContainerLogs(
        props.id,
        source.value,
        lines.value,
        live,
        signal,
      )
      if (signal.aborted) return
      fileSize.value = size
      pinned = true
      text.value = ''
      truncated.value = false
      if (live) state.value = 'live'
      const reader = stream.getReader()
      const decoder = new TextDecoder()
      while (!signal.aborted) {
        const { done, value } = await reader.read()
        if (signal.aborted) return
        pending += decoder.decode(value, { stream: !done })
        if (done) break
        if (pending.length >= maxChars) flush()
        else flushTimer ??= window.setTimeout(flush, 60)
      }
    } catch (e) {
      if (signal.aborted) return
      const failure = e as ApiErrorResponse
      if (!live || failure.status) {
        error.value = failure
        state.value = 'idle'
        return
      }
    } finally {
      flush()
    }
    if (signal.aborted) return
    state.value = live ? 'reconnecting' : 'idle'
    if (live) retry = window.setTimeout(() => reload.value++, 3000)
  },
  { immediate: true },
)
</script>

<template>
  <div class="toolbar">
    <select v-model.number="lines" aria-label="Lines">
      <option v-for="n in [100, 500, 1000, 5000]" :key="n" :value="n">Last {{ n }}</option>
    </select>
    <span v-if="tty" class="muted">TTY combines stdout and stderr</span>
    <select v-else v-model="source" aria-label="Log stream">
      <option value="all">stdout + stderr</option>
      <option value="stdout">stdout</option>
      <option value="stderr">stderr</option>
    </select>
    <label v-if="running"><input v-model="follow" type="checkbox" /> Follow</label>
    <span v-if="state === 'live'" class="good dot">Live</span>
    <span v-else-if="state === 'reconnecting'" class="muted">Reconnecting…</span>
    <span v-else-if="!running" class="muted">Container stopped</span>
    <button class="secondary" @click="reload++">Reload</button>
    <a :href="containerLogsDownloadUrl(id, source)" download>
      {{ source === 'all' ? 'Download all logs' : `Download ${source}` }}
    </a>
    <span
      v-if="fileSize !== undefined"
      class="muted"
      title="Current log file on disk, including both streams. Excludes rotated files."
      >{{ formatBytes(fileSize) }} on disk</span
    >
  </div>
  <ErrorMessage :error="error" @dismiss="error = undefined" />
  <div v-if="truncated" class="muted">Preview shortened. Download the file for the full log.</div>
  <pre
    ref="output"
    @scroll="updatePinned"
    tabindex="0"
    aria-label="Container logs"
  ><template v-if="text">{{ text }}</template><span v-else class="muted">{{ state === 'loading' ? 'Loading logs…' : 'No log entries' }}</span></pre>
</template>

<style scoped>
.toolbar a {
  margin-left: auto;
  font-weight: 500;
}
pre {
  margin: 0;
  height: 55dvh;
  overflow: auto;
  overscroll-behavior: contain;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
  padding: 12px;
  line-height: 1.6;
  background: var(--lighter-bg-color);
  border: var(--border);
  border-radius: var(--border-radius);
}
@media (max-width: 700px) {
  pre {
    height: clamp(180px, 100dvh - 540px - env(safe-area-inset-bottom), 55dvh);
  }
}
</style>
