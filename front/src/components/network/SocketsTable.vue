<script setup lang="ts">
import { computed, ref } from 'vue'
import { getSockets, type Socket } from '@/api/network'
import type { ApiErrorResponse } from '@/api/client'
import { useInterval } from '@/utils/hooks'
import LoaderBlock from '../LoaderBlock.vue'
import ErrorMessage from '../ErrorMessage.vue'

const sockets = ref<Socket[]>()
const error = ref<ApiErrorResponse>()
const listeningOnly = ref(true)
const protocol = ref<'all' | 'tcp' | 'udp'>('all')
const search = ref('')

useInterval(
  async () => {
    try {
      sockets.value = await getSockets()
      error.value = undefined
    } catch (e) {
      error.value = e as ApiErrorResponse
    }
  },
  3000,
  true,
)

function endpoint(addr: string, port: number) {
  return addr.includes(':') ? `[${addr}]:${port}` : `${addr}:${port}`
}

function isListening(s: Socket) {
  return s.state === 'LISTEN' || s.state === 'UNCONN'
}

/** Listening on every interface, so reachable from other hosts unless a firewall blocks it */
function isExposed(s: Socket) {
  return isListening(s) && (s.localAddr === '0.0.0.0' || s.localAddr === '::')
}

/** Like endpoint(), but shows the any address as "*" like ss does */
function localEndpoint(s: Socket) {
  return isExposed(s) ? `*:${s.localPort}` : endpoint(s.localAddr, s.localPort)
}

const filtered = computed(() => {
  const query = search.value.trim().toLowerCase()
  return (sockets.value ?? [])
    .filter((s) => !listeningOnly.value || isListening(s))
    .filter((s) => protocol.value === 'all' || s.protocol === protocol.value)
    .filter(
      (s) =>
        !query ||
        [
          endpoint(s.localAddr, s.localPort),
          localEndpoint(s),
          endpoint(s.remoteAddr, s.remotePort),
          s.state,
          s.process,
          s.pid ? String(s.pid) : '',
          s.user,
        ].some((field) => field?.toLowerCase().includes(query)),
    )
    .sort(
      (a, b) =>
        a.protocol.localeCompare(b.protocol) ||
        a.localPort - b.localPort ||
        a.family - b.family ||
        a.remotePort - b.remotePort,
    )
})

const listeningCount = computed(() => (sockets.value ?? []).filter(isListening).length)
const exposedCount = computed(() => (sockets.value ?? []).filter(isExposed).length)
</script>

<template>
  <section>
    <div class="toolbar">
      <h3>Sockets</h3>
      <span v-if="sockets" class="muted">
        {{ sockets.length }} total · {{ listeningCount }} listening · {{ exposedCount }} on all
        interfaces
      </span>
      <div class="filters">
        <input v-model="search" type="search" placeholder="Port, address, process, user..." />
        <select v-model="protocol">
          <option value="all">TCP + UDP</option>
          <option value="tcp">TCP</option>
          <option value="udp">UDP</option>
        </select>
        <label><input v-model="listeningOnly" type="checkbox" /> Listening only</label>
      </div>
    </div>

    <ErrorMessage :error="error" @dismiss="error = undefined" />

    <table v-if="sockets" class="data-table">
      <thead>
        <tr>
          <th>Proto</th>
          <th
            title="LISTEN: waiting for TCP connections. UNCONN: unconnected UDP socket, receiving datagrams. ESTAB: open connection. TIME-WAIT: closed connection the kernel still remembers"
          >
            State
          </th>
          <th>Local address</th>
          <th title="The other side of the connection. Empty (0.0.0.0:0) for listening sockets">
            Peer address
          </th>
          <th>Process</th>
          <th>User</th>
          <th
            class="num"
            title="Received bytes the process hasn't read yet. For listening TCP sockets: connections waiting to be accepted"
          >
            Recv-Q
          </th>
          <th
            class="num"
            title="Bytes not acknowledged by the peer yet (TCP) or not sent yet (UDP)"
          >
            Send-Q
          </th>
        </tr>
      </thead>
      <tbody>
        <tr
          v-for="s in filtered"
          :key="`${s.protocol}${s.family}-${s.inode}-${s.localPort}-${s.remoteAddr}-${s.remotePort}`"
          :class="{ exposed: isExposed(s) }"
        >
          <td>{{ s.protocol }}{{ s.family === 6 ? '6' : '' }}</td>
          <td :class="{ muted: s.state === 'TIME-WAIT' }">{{ s.state }}</td>
          <td>
            <span class="mono">{{ localEndpoint(s) }}</span>
            <span
              v-if="isExposed(s)"
              class="badge"
              :title="`Listening on every interface (${s.localAddr}): reachable from other hosts unless a firewall blocks it`"
            >
              all interfaces
            </span>
          </td>
          <td class="mono muted">{{ endpoint(s.remoteAddr, s.remotePort) }}</td>
          <td>
            <RouterLink
              v-if="s.pid"
              :to="{ path: '/processes', query: { search: String(s.pid) } }"
              title="Show in processes"
            >
              {{ s.process }} <span class="muted">({{ s.pid }})</span>
            </RouterLink>
            <span
              v-else
              class="muted"
              title="Owned by another user: run the panel as root to see it"
            >
              -
            </span>
          </td>
          <td>{{ s.user }}</td>
          <td class="num mono">{{ s.recvQ }}</td>
          <td class="num mono">{{ s.sendQ }}</td>
        </tr>
        <tr v-if="filtered.length === 0">
          <td colspan="8" class="muted">No sockets</td>
        </tr>
      </tbody>
    </table>
    <LoaderBlock v-else-if="!error" />
  </section>
</template>

<style scoped>
.toolbar {
  display: flex;
  align-items: center;
  gap: 16px;
  margin-bottom: 8px;
}

h3 {
  margin: 0;
}

.filters {
  margin-left: auto;
  display: flex;
  align-items: center;
  gap: 8px;
}

input[type='search'],
select {
  background-color: var(--lighter-bg-color);
  color: var(--text-color);
  border: var(--border);
  border-radius: var(--border-radius);
  padding: 4px 8px;
}

input[type='search'] {
  width: 240px;
}

.num {
  text-align: right;
}

/* Inset shadow instead of a border, so the columns don't shift */
tr.exposed td:first-child {
  box-shadow: inset 3px 0 0 var(--warning-color);
}

.badge {
  margin-left: 8px;
  padding: 0 6px;
  font-size: 0.8em;
  white-space: nowrap;
  color: var(--warning-color);
  border: var(--border-size) solid var(--warning-color);
  border-radius: var(--border-radius);
}

.muted {
  color: var(--secondary-text-color);
}
</style>
