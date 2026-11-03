<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  getProcesses,
  signalProcess,
  type Process,
  type ProcessSignal,
  type ProcessState,
  type ProcessesResponse,
} from '@/api/processes'
import type { ApiErrorResponse } from '@/api/client'
import { useAction, useInterval } from '@/utils/hooks'
import { formatBytes } from '@/utils/string'
import { formatDate, formatRelativeTime } from '@/utils/time'
import ErrorMessage from '@/components/ErrorMessage.vue'
import LoaderBlock from '@/components/LoaderBlock.vue'
import SystemOverview from '@/components/system-overview/SystemOverview.vue'

type SortKey = 'pid' | 'user' | 'command' | 'state' | 'cpu' | 'memory' | 'threads' | 'startTime'

const STATES: Record<ProcessState, string> = {
  R: 'Running',
  S: 'Sleeping',
  D: 'Disk sleep',
  Z: 'Zombie',
  T: 'Stopped',
  t: 'Traced',
  I: 'Idle',
  X: 'Dead',
}

const COLUMNS: { key: SortKey; label: string; title?: string; num?: boolean }[] = [
  { key: 'pid', label: 'PID', title: 'Process ID', num: true },
  { key: 'user', label: 'User', title: 'Effective user the process runs as' },
  { key: 'command', label: 'Command', title: 'Command line. Kernel threads are shown as [name]' },
  {
    key: 'state',
    label: 'State',
    title:
      'Running: on a CPU or waiting for one. Sleeping: waiting for an event. ' +
      'Disk sleep: waiting for I/O, cannot be interrupted. Zombie: exited, waiting for its parent to collect it. ' +
      'Stopped: paused by a signal',
  },
  {
    key: 'cpu',
    label: 'CPU%',
    title:
      'Share of one CPU core over the last refresh, like top: a busy multithreaded process can exceed 100%',
    num: true,
  },
  {
    key: 'memory',
    label: 'Memory',
    title: 'Resident memory (RSS): RAM used by the process, including shared libraries',
    num: true,
  },
  { key: 'threads', label: 'Threads', num: true },
  { key: 'startTime', label: 'Started', title: 'When the process started' },
]

const response = ref<ProcessesResponse>()
const loadError = ref<ApiErrorResponse>()
// Separate from loadError, so that a refresh doesn't hide a failed signal
const { error, run } = useAction()
const route = useRoute()
const router = useRouter()
// Kept in the URL, so that other pages can link to a filtered list (e.g. /processes?search=1234)
const search = ref(typeof route.query.search === 'string' ? route.query.search : '')
watch(search, (value) => {
  // undefined removes the parameter
  router.replace({ query: { ...route.query, search: value || undefined } })
})
const hideKernel = ref(true)
const sortKey = ref<SortKey>('cpu')
const sortDesc = ref(true)
const pendingPids = ref(new Set<number>())

useInterval(
  async () => {
    try {
      response.value = await getProcesses()
      loadError.value = undefined
    } catch (e) {
      loadError.value = e as ApiErrorResponse
    }
  },
  2000,
  true,
)

const processes = computed(() => response.value?.processes ?? [])

const filtered = computed(() => {
  const query = search.value.trim().toLowerCase()
  // A number is a PID, not part of a command line: it shows exactly that process, even a kernel thread
  const pid = /^\d+$/.test(query) ? Number(query) : undefined
  const key = sortKey.value
  const direction = sortDesc.value ? -1 : 1
  return processes.value
    .filter((p) => pid !== undefined || !hideKernel.value || !p.kernel)
    .filter((p) =>
      pid !== undefined
        ? p.pid === pid
        : !query || p.command.toLowerCase().includes(query) || p.user.toLowerCase().includes(query),
    )
    .sort((a, b) => {
      const x = a[key]
      const y = b[key]
      const order = typeof x === 'string' ? x.localeCompare(y as string) : x - (y as number)
      // PID keeps rows with equal values from jumping around between refreshes
      return order * direction || a.pid - b.pid
    })
})

const summary = computed(() => {
  const list = processes.value
  return {
    total: list.length,
    kernel: list.filter((p) => p.kernel).length,
    running: list.filter((p) => p.state === 'R').length,
    zombie: list.filter((p) => p.state === 'Z').length,
    cpu: list.reduce((sum, p) => sum + p.cpu, 0),
  }
})

function sortBy(key: SortKey) {
  if (sortKey.value === key) {
    sortDesc.value = !sortDesc.value
  } else {
    sortKey.value = key
    // Numbers are most interesting from the largest, text from A
    sortDesc.value = ['cpu', 'memory', 'threads', 'startTime'].includes(key)
  }
}

async function signal(p: Process, signal: ProcessSignal) {
  const question =
    signal === 'TERM'
      ? `Terminate ${p.name} (PID ${p.pid})? It will be asked to exit.`
      : `Kill ${p.name} (PID ${p.pid})? It will be stopped immediately and may lose unsaved data.`
  if (!confirm(question)) return
  pendingPids.value.add(p.pid)
  await run(() => signalProcess(p.pid, signal))
  pendingPids.value.delete(p.pid)
}
</script>

<template>
  <div class="processes">
    <SystemOverview class="overview" />
    <div class="toolbar">
      <h2>Processes</h2>
      <span v-if="response" class="muted">
        {{ summary.total }} total ({{ summary.kernel }} kernel threads) · {{ summary.running }}
        running
        <template v-if="summary.zombie"> · {{ summary.zombie }} zombie</template>
        · CPU {{ summary.cpu.toFixed(0) }}% of {{ response.cores * 100 }}%
      </span>
      <div class="filters">
        <input v-model="search" type="search" placeholder="PID, command, user..." />
        <label><input v-model="hideKernel" type="checkbox" /> Hide kernel threads</label>
      </div>
    </div>

    <ErrorMessage :error="loadError" @dismiss="loadError = undefined" />
    <ErrorMessage :error="error" @dismiss="error = undefined" />

    <table v-if="response" class="data-table">
      <thead>
        <tr>
          <th
            v-for="column in COLUMNS"
            :key="column.key"
            :class="['sortable', { num: column.num }]"
            :title="column.title"
            @click="sortBy(column.key)"
          >
            {{ column.label }}
            <span class="sort-arrow">{{
              sortKey === column.key ? (sortDesc ? '▼' : '▲') : ''
            }}</span>
          </th>
          <th></th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="p in filtered" :key="p.pid">
          <td class="num mono">{{ p.pid }}</td>
          <td>{{ p.user }}</td>
          <td class="command mono" :title="p.command">
            <span :class="{ muted: p.kernel }">{{ p.command }}</span>
          </td>
          <td :class="['state', { warning: p.state === 'Z' || p.state === 'D' }]">
            {{ STATES[p.state] ?? p.state }}
          </td>
          <td class="num mono">{{ p.cpu.toFixed(1) }}</td>
          <td class="num mono" :title="`${p.memoryPercent.toFixed(1)}% of RAM`">
            {{ formatBytes(p.memory) }}
          </td>
          <td class="num mono">{{ p.threads }}</td>
          <td class="muted nowrap" :title="formatDate(p.startTime)">
            {{ formatRelativeTime(p.startTime) }}
          </td>
          <td>
            <div v-if="!p.kernel" class="actions">
              <button
                class="secondary"
                :disabled="pendingPids.has(p.pid)"
                title="Send SIGTERM: ask the process to exit"
                @click="signal(p, 'TERM')"
              >
                Terminate
              </button>
              <button
                class="danger"
                :disabled="pendingPids.has(p.pid)"
                title="Send SIGKILL: stop the process immediately"
                @click="signal(p, 'KILL')"
              >
                Kill
              </button>
            </div>
          </td>
        </tr>
        <tr v-if="filtered.length === 0">
          <td :colspan="COLUMNS.length + 1" class="muted">No processes</td>
        </tr>
      </tbody>
    </table>
    <LoaderBlock v-else-if="!loadError" />
  </div>
</template>

<style scoped>
.overview {
  margin-bottom: 24px;
}

.toolbar {
  display: flex;
  align-items: center;
  gap: 16px;
  margin-bottom: 12px;
}

h2 {
  margin: 0;
}

.filters {
  margin-left: auto;
  display: flex;
  align-items: center;
  gap: 8px;
}

input[type='search'] {
  width: 240px;
  background-color: var(--lighter-bg-color);
  color: var(--text-color);
  border: var(--border);
  border-radius: var(--border-radius);
  padding: 4px 8px;
}

.sortable {
  cursor: pointer;
  user-select: none;
}

.sort-arrow {
  display: inline-block;
  width: 1em;
  font-size: 0.8em;
}

.num {
  text-align: right;
}

.command {
  max-width: 0;
  width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.state,
.nowrap {
  white-space: nowrap;
}

.warning {
  color: var(--warning-color);
}

.muted {
  color: var(--secondary-text-color);
}

.actions button {
  padding: 0.1em 0.5em;
  font-size: 0.85em;
}
</style>
