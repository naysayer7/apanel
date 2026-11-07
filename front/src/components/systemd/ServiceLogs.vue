<script setup lang="ts">
import { computed, nextTick, onUnmounted, ref, watch } from 'vue'
import { followLogsUrl, getLogs, type LogEntry, type Scope } from '@/api/systemd'
import type { ApiErrorResponse } from '@/api/client'
import ErrorMessage from '../ErrorMessage.vue'

const props = defineProps<{
  scope: Scope
  name: string
}>()

const PRIORITIES = [
  { value: 7, label: 'All' },
  { value: 5, label: 'Notice and worse' },
  { value: 4, label: 'Warnings and worse' },
  { value: 3, label: 'Errors and worse' },
]
const LINE_COUNTS = [100, 500, 1000, 5000]
const PRIORITY_NAMES = [
  'emergency',
  'alert',
  'critical',
  'error',
  'warning',
  'notice',
  'info',
  'debug',
]

const entries = ref<LogEntry[]>([])
const error = ref<ApiErrorResponse>()
const warning = ref('')
const priority = ref(7)
const lines = ref(500)
const follow = ref(true)
const filter = ref('')
const loading = ref(false)
/** "live" while following, "reconnecting" after a dropped connection */
const streamState = ref<'off' | 'live' | 'reconnecting'>('off')
const output = ref<HTMLElement>()
let source: EventSource | undefined
let loadId = 0

const shown = computed(() => {
  const query = filter.value.trim().toLowerCase()
  if (!query) return entries.value
  return entries.value.filter(
    (e) => e.message.toLowerCase().includes(query) || e.identifier?.toLowerCase().includes(query),
  )
})

function isAtBottom() {
  const el = output.value
  return !el || el.scrollHeight - el.scrollTop - el.clientHeight < 40
}

async function scrollToBottom() {
  await nextTick()
  if (output.value) output.value.scrollTop = output.value.scrollHeight
}

function stopFollowing() {
  source?.close()
  source = undefined
  streamState.value = 'off'
}

/** Follows new entries after the last loaded one, so that none is missed or shown twice */
function startFollowing() {
  stopFollowing()
  const last = entries.value[entries.value.length - 1]
  source = new EventSource(followLogsUrl(props.scope, props.name, priority.value, last?.cursor))
  source.addEventListener('open', () => (streamState.value = 'live'))
  source.addEventListener('message', (event) => {
    const atBottom = isAtBottom()
    entries.value.push(JSON.parse(event.data))
    // Keeps memory bounded on busy services
    if (entries.value.length > lines.value)
      entries.value.splice(0, entries.value.length - lines.value)
    if (atBottom) scrollToBottom()
  })
  // EventSource reconnects by itself and resumes after the last entry (Last-Event-ID)
  source.addEventListener('error', () => {
    streamState.value = source?.readyState === EventSource.CLOSED ? 'off' : 'reconnecting'
  })
}

async function load() {
  const id = ++loadId
  stopFollowing()
  loading.value = true
  try {
    const logs = await getLogs(props.scope, props.name, lines.value, priority.value)
    // A newer load started meanwhile
    if (id !== loadId) return
    entries.value = logs.entries
    warning.value = logs.warning ?? ''
    error.value = undefined
    scrollToBottom()
    if (follow.value) startFollowing()
  } catch (e) {
    if (id === loadId) error.value = e as ApiErrorResponse
  } finally {
    if (id === loadId) loading.value = false
  }
}

watch([() => props.scope, () => props.name, priority, lines], load, { immediate: true })
watch(follow, (on) => (on ? startFollowing() : stopFollowing()))
onUnmounted(stopFollowing)

function formatTime(micros: number) {
  const date = new Date(micros / 1000)
  const time = date.toLocaleTimeString(undefined, { hour12: false })
  return date.toDateString() === new Date().toDateString()
    ? time
    : `${date.toLocaleDateString(undefined, { month: 'short', day: 'numeric' })} ${time}`
}

/** Errors and warnings get a word, not only a color */
function tag(e: LogEntry) {
  if (e.priority <= 3) return 'ERR'
  if (e.priority === 4) return 'WARN'
  return ''
}
</script>

<template>
  <section class="logs">
    <div class="toolbar">
      <h4>Logs</h4>
      <select v-model.number="priority" aria-label="Priority">
        <option v-for="p in PRIORITIES" :key="p.value" :value="p.value">{{ p.label }}</option>
      </select>
      <select
        v-model.number="lines"
        aria-label="Lines"
        title="How many of the latest entries to show"
      >
        <option v-for="n in LINE_COUNTS" :key="n" :value="n">Last {{ n }}</option>
      </select>
      <label title="Show new entries as they are logged">
        <input v-model="follow" type="checkbox" />
        Follow
        <span v-if="streamState === 'live'" class="live">● live</span>
        <span v-else-if="streamState === 'reconnecting'" class="muted">reconnecting...</span>
      </label>
      <input v-model="filter" type="search" placeholder="Filter lines..." class="filter" />
      <button class="secondary" :disabled="loading" @click="load">Reload</button>
    </div>

    <ErrorMessage :error="error" @dismiss="error = undefined" />
    <div v-if="warning" class="notice">{{ warning }}</div>

    <div ref="output" class="output">
      <div
        v-for="e in shown"
        :key="e.cursor"
        :class="['line', `p${Math.min(e.priority, 7)}`]"
        :title="PRIORITY_NAMES[e.priority]"
      >
        <span class="time">{{ formatTime(e.time) }}</span>
        <span class="source"
          >{{ e.identifier }}<template v-if="e.pid">[{{ e.pid }}]</template></span
        >
        <span v-if="tag(e)" class="tag">{{ tag(e) }}</span>
        <span class="message">{{ e.message }}</span>
      </div>
      <div v-if="!loading && shown.length === 0" class="empty">
        {{ entries.length ? 'No lines match the filter' : 'No log entries' }}
      </div>
    </div>
  </section>
</template>

<style scoped>
.toolbar {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 8px;
}

h4 {
  margin: 0 8px 0 0;
  border: none;
  padding: 0;
}

select,
input[type='search'] {
  background-color: var(--lighter-bg-color);
  color: var(--text-color);
  border: var(--border);
  border-radius: var(--border-radius);
  padding: 4px 8px;
}

.filter {
  margin-left: auto;
  width: 220px;
}

.live {
  color: var(--success-color);
  font-size: 0.85em;
}

.notice {
  padding: 8px 12px;
  margin-bottom: 8px;
  border: var(--border-size) solid var(--info-color);
  border-radius: var(--border-radius);
}

.output {
  height: 60vh;
  overflow: auto;
  padding: 8px;
  background-color: var(--lighter-bg-color);
  border: var(--border);
  border-radius: var(--border-radius);
  font-family: var(--monospace-font);
  font-size: 0.85em;
  line-height: 1.5;
}

.line {
  display: flex;
  gap: 10px;
  white-space: pre-wrap;
  word-break: break-word;
}

.time,
.source {
  flex-shrink: 0;
  color: var(--secondary-text-color);
}

.message {
  min-width: 0;
}

.tag {
  flex-shrink: 0;
  font-weight: bold;
}

.p0,
.p1,
.p2,
.p3 {
  color: var(--danger-color);
}

.p4 {
  color: var(--warning-color);
}

.p7 .message {
  color: var(--secondary-text-color);
}

.empty {
  color: var(--secondary-text-color);
}
</style>
