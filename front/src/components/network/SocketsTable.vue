<script setup lang="ts">
import SearchField from '@/components/SearchField.vue'
import { computed, ref } from 'vue'
import { getSockets, type Socket } from '@/api/network'
import type { ApiErrorResponse } from '@/api/client'
import { useInterval } from '@/utils/hooks'
import LoaderBlock from '../LoaderBlock.vue'
import ErrorMessage from '../ErrorMessage.vue'

const sockets = ref<Socket[]>()
const error = ref<ApiErrorResponse>()
const state = ref('all')
const protocol = ref<'all' | 'tcp' | 'udp'>('all')
const search = ref('')

async function refresh() {
  try {
    sockets.value = await getSockets()
    error.value = undefined
  } catch (e) {
    error.value = e as ApiErrorResponse
  }
}
useInterval(refresh, 3000, true)
defineExpose({ refresh })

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
    .filter(
      (s) =>
        state.value === 'all' ||
        (state.value === 'listening' ? isListening(s) : s.state === state.value),
    )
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
        <SearchField v-model="search" placeholder="Port, address, process, user..." />
        <select v-model="protocol" aria-label="Protocol">
          <option value="all">TCP + UDP</option>
          <option value="tcp">TCP</option>
          <option value="udp">UDP</option>
        </select>
        <select v-model="state" aria-label="Socket state">
          <option value="all">All states</option>
          <option value="listening">Listening</option>
          <option
            v-for="value in new Set(sockets?.filter((s) => !isListening(s)).map((s) => s.state))"
            :key="value"
          >
            {{ value }}
          </option>
        </select>
      </div>
    </div>

    <ErrorMessage :error="error" @dismiss="error = undefined" />

    <table v-if="sockets" class="data-table compact">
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
          <td class="dot" :class="s.state === 'ESTAB' ? 'good' : 'muted'">
            {{ isListening(s) ? 'Listening' : s.state === 'ESTAB' ? 'Established' : s.state }}
          </td>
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
          <td class="mono muted">
            {{ isListening(s) ? '—' : endpoint(s.remoteAddr, s.remotePort) }}
          </td>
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
          <td class="num mono"><span>Recv-Q </span>{{ s.recvQ }}</td>
          <td class="num mono"><span>Send-Q </span>{{ s.sendQ }}</td>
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
.filters {
  margin-left: auto;
}
.filters label {
  width: 240px;
}
td:not(:nth-child(2)) {
  font-family: var(--monospace-font);
}
td:nth-child(2) {
  white-space: nowrap;
}
/* Inset shadow instead of a border, so the columns don't shift */
tr.exposed td:first-child {
  box-shadow: inset 3px 0 0 var(--exposed-marker);
}

.badge {
  display: inline-block;
  font-family: 'Inter Variable', sans-serif;
  line-height: 16px;
  margin-left: 8px;
  padding: 0 6px;
  font-size: 11px;
  white-space: nowrap;
  color: var(--exposed-text);
  border: var(--border-size) solid var(--exposed-border);
  border-radius: var(--border-radius);
}

.muted {
  color: var(--secondary-text-color);
}
td.num span {
  display: none;
}
@media (max-width: 700px) {
  h3 {
    display: none;
  }
  .filters {
    display: grid;
    width: 100%;
    grid-template-columns: 1fr 1fr;
  }
  .filters label {
    grid-column: 1/-1;
    width: 100%;
  }
  select {
    min-width: 0;
  }
  table {
    --columns: 42% 31% 27%;
    font-size: 11px;
  }
  th:nth-child(1),
  th:nth-child(4),
  th:nth-child(n + 6) {
    display: none;
  }
  tr :nth-child(2) {
    grid-column: 3;
    grid-row: 1;
  }
  tr :nth-child(3) {
    grid-column: 1;
    grid-row: 1;
  }
  tr :nth-child(5) {
    grid-column: 2;
    grid-row: 1;
  }
  tr td:first-child:not([colspan]) {
    grid-column: 3;
    grid-row: 2;
  }
  tr td:nth-child(6) {
    grid-column: 2;
    grid-row: 2;
  }
  tr td:nth-child(4) {
    grid-column: 1;
    grid-row: 2;
  }
  tr td.num {
    color: var(--secondary-text-color);
    text-align: left;
    font-size: 10px;
  }
  td.num span {
    display: inline;
  }
  tr.exposed td:first-child {
    box-shadow: none;
  }
  tr.exposed {
    box-shadow: inset 3px 0 var(--exposed-marker);
  }
  .badge {
    display: block;
    width: fit-content;
    margin: 4px 0 0;
  }
}
</style>
