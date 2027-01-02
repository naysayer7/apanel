<script setup lang="ts">
import { computed, nextTick, onUnmounted, ref, watch } from 'vue'
import LogToolbar from '../LogToolbar.vue'
import {
  serviceLogsDownloadUrl,
  followLogsUrl,
  getLogs,
  type LogEntry,
  type Scope,
} from '@/api/systemd'
import type { ApiErrorResponse } from '@/api/client'
import ErrorMessage from '../ErrorMessage.vue'

const props = defineProps<{
  scope: Scope
  name: string
}>()

const PRIORITIES = [
  { value: 7, label: 'All priorities' },
  { value: 5, label: 'Notice and worse' },
  { value: 4, label: 'Warnings and worse' },
  { value: 3, label: 'Errors and worse' },
]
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
watch(follow, (on) => (on && !loading.value ? startFollowing() : stopFollowing()))
onUnmounted(() => {
  loadId++
  stopFollowing()
})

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
    <LogToolbar
      title="Logs"
      v-model:lines="lines"
      v-model:follow="follow"
      v-model:filter="filter"
      :state="streamState"
      :loading="loading"
      :download="serviceLogsDownloadUrl(scope, name, priority)"
      :download-label="priority === 7 ? 'Download all logs' : 'Download filtered'"
      @reload="load"
    >
      <select v-model.number="priority" aria-label="Priority">
        <option v-for="p in PRIORITIES" :key="p.value" :value="p.value">{{ p.label }}</option>
      </select>
    </LogToolbar>

    <ErrorMessage :error="error" @dismiss="error = undefined" />
    <div v-if="warning" class="notice">{{ warning }}</div>

    <div class="journal">
      <div class="columns"><span>Time</span><span>Source</span><span>Message</span></div>
      <div ref="output" class="output" tabindex="0" aria-label="Service logs">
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
          <span class="message"
            ><strong v-if="tag(e)">{{ tag(e) }} </strong>{{ e.message }}</span
          >
        </div>
        <div v-if="!loading && shown.length === 0" class="empty">
          {{ entries.length ? 'No lines match the filter' : 'No log entries' }}
        </div>
      </div>
    </div>
  </section>
</template>

<style scoped>
.logs,
.journal {
  display: flex;
  flex-direction: column;
  flex: 1;
  min-width: 0;
}
.logs {
  gap: 10px;
}
.notice {
  padding: 8px 12px;
  border: 1px solid var(--info-color);

  overflow-wrap: anywhere;
}
.journal {
  min-height: 220px;
  border: var(--border);
  border-radius: var(--border-radius);
  background: var(--bg-color);
}
.output {
  flex: 1 0 0;
  overflow: auto;
  overscroll-behavior: contain;
  font-family: var(--monospace-font);
}
.line,
.columns {
  display: grid;
  grid-template-columns: 14% 22% minmax(0, 1fr);
  padding: 6px 12px;
  line-height: 17px;
  border-bottom: var(--border);
  overflow-wrap: anywhere;
}
.columns {
  background: var(--lighter-bg-color);
  font-size: 11px;
  font-weight: 600;
}
.line:nth-child(even) {
  background: var(--stripe);
}
.line:hover {
  background: var(--hover-bg-color);
}
.time,
.source {
  padding-right: 10px;
}
.columns,
.time,
.empty,
.p7 .message {
  color: var(--secondary-text-color);
}
.empty {
  padding: 12px;
}
.message {
  white-space: pre-wrap;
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
@media (max-width: 700px) {
  .columns {
    display: none;
  }
  .journal {
    flex: auto;
    height: max(240px, 100dvh - 482px - env(safe-area-inset-bottom));
  }
  .line {
    margin: 0 12px;
    padding: 10px 0;
    grid-template-columns: auto minmax(0, 1fr);
    row-gap: 5px;
    line-height: 18px;
  }
  .line:nth-child(even) {
    background: transparent;
  }
  .time,
  .source {
    color: var(--secondary-text-color);
    font-size: 11px;
  }
  .message {
    grid-column: 1/-1;
  }
}
</style>
