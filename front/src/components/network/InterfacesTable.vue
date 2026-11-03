<script setup lang="ts">
import { computed, ref } from 'vue'
import { getNetworkInterfaces, type NetworkInterface } from '@/api/network'
import type { ApiErrorResponse } from '@/api/client'
import { useInterval } from '@/utils/hooks'
import { formatBytes } from '@/utils/string'
import StatusIndicator from '../StatusIndicator.vue'
import LoaderBlock from '../LoaderBlock.vue'
import ErrorMessage from '../ErrorMessage.vue'
import RateSparkline from './RateSparkline.vue'

const interfaces = ref<NetworkInterface[]>()
const error = ref<ApiErrorResponse>()
const showContainer = ref(false)

/** Interfaces created for containers and VMs: veth pairs and Docker/Podman/libvirt bridges */
const CONTAINER_INTERFACE = /^(veth|docker|podman|br-|cni|virbr|vnet|flannel|cali)/

function isContainer(i: NetworkInterface) {
  return i.virtual && CONTAINER_INTERFACE.test(i.name)
}

useInterval(
  async () => {
    try {
      interfaces.value = await getNetworkInterfaces()
      error.value = undefined
    } catch (e) {
      error.value = e as ApiErrorResponse
    }
  },
  1000,
  true,
)

/** Physical interfaces first, loopback last */
const sorted = computed(() => {
  const rank = (i: NetworkInterface) => (i.loopback ? 2 : i.virtual ? 1 : 0)
  return [...(interfaces.value ?? [])].sort(
    (a, b) => rank(a) - rank(b) || a.name.localeCompare(b.name),
  )
})
const visible = computed(() => sorted.value.filter((i) => showContainer.value || !isContainer(i)))
const hiddenCount = computed(() => sorted.value.length - visible.value.length)

function current(rates: number[]) {
  return rates[rates.length - 1] ?? 0
}

function problems(i: NetworkInterface) {
  const parts = []
  if (i.rxErrors || i.txErrors) parts.push(`${i.rxErrors}/${i.txErrors} errors`)
  if (i.rxDropped || i.txDropped) parts.push(`${i.rxDropped}/${i.txDropped} dropped`)
  return parts.join(', ')
}
</script>

<template>
  <section>
    <div class="toolbar">
      <h3>Interfaces</h3>
      <label>
        <input v-model="showContainer" type="checkbox" />
        Show container interfaces
        <span v-if="hiddenCount" class="muted">({{ hiddenCount }} hidden)</span>
      </label>
    </div>

    <ErrorMessage :error="error" @dismiss="error = undefined" />

    <table v-if="interfaces" class="data-table">
      <thead>
        <tr>
          <th class="narrow"></th>
          <th>Name</th>
          <th>Addresses</th>
          <th class="num" title="Received (download): incoming bytes per second">
            <span class="swatch rx-swatch"></span>RX/s
          </th>
          <th class="num" title="Transmitted (upload): outgoing bytes per second">
            <span class="swatch tx-swatch"></span>TX/s
          </th>
          <th
            title="Received (blue) and transmitted (orange) bytes per second over the last 60 seconds. Hover the chart for values"
          >
            Last minute
          </th>
          <th class="num" title="Bytes received since the interface came up (usually since boot)">
            RX total
          </th>
          <th
            class="num"
            title="Bytes transmitted since the interface came up (usually since boot)"
          >
            TX total
          </th>
          <th
            title="Received/transmitted packets with errors, and packets dropped (e.g. full buffers or filtered by the kernel), since the interface came up"
          >
            Errors
          </th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="i in visible" :key="i.name">
          <td>
            <StatusIndicator :state="i.up ? 'green' : 'gray'" :tooltip="i.up ? 'up' : 'down'" />
          </td>
          <td>
            <div>{{ i.name }}</div>
            <div class="muted small">
              {{
                [i.virtual ? 'virtual' : '', i.mac, i.mtu ? `MTU ${i.mtu}` : '']
                  .filter(Boolean)
                  .join(' · ')
              }}
            </div>
          </td>
          <td class="mono small">
            <div v-for="addr in i.addrs" :key="addr">{{ addr }}</div>
          </td>
          <td class="num mono">{{ formatBytes(current(i.rxRate)) }}</td>
          <td class="num mono">{{ formatBytes(current(i.txRate)) }}</td>
          <td><RateSparkline :rx="i.rxRate" :tx="i.txRate" /></td>
          <td class="num mono">{{ formatBytes(i.rxBytes) }}</td>
          <td class="num mono">{{ formatBytes(i.txBytes) }}</td>
          <td :class="['small', { muted: !problems(i) }]">{{ problems(i) || 'None' }}</td>
        </tr>
        <tr v-if="visible.length === 0">
          <td colspan="9" class="muted">No interfaces</td>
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
  justify-content: space-between;
  margin-bottom: 8px;
}

h3 {
  margin: 0;
}

.narrow {
  width: 24px;
}

.num {
  text-align: right;
  white-space: nowrap;
}

.small {
  font-size: 0.85em;
}

.muted {
  color: var(--secondary-text-color);
}
</style>
