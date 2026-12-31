<script setup lang="ts">
import { computed } from 'vue'
import { getDockerNetworks } from '@/api/docker/docker'
import { shortId, useDockerResource } from '@/utils/docker'
import { formatRelativeTime } from '@/utils/time'
import ErrorMessage from '@/components/ErrorMessage.vue'
import LoaderBlock from '@/components/LoaderBlock.vue'

const { data: networks, error } = useDockerResource(getDockerNetworks, ['network', 'container'])

const sorted = computed(() =>
  [...(networks.value ?? [])].sort((a, b) => a.name.localeCompare(b.name)),
)
</script>

<template>
  <div>
    <ErrorMessage :error="error" @dismiss="error = undefined" />

    <table v-if="networks" class="data-table resources">
      <thead>
        <tr>
          <th>Name</th>
          <th>Network ID</th>
          <th>Driver</th>
          <th>Scope</th>
          <th>Subnet</th>
          <th>Containers</th>
          <th>Created</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="network in sorted" :key="network.id">
          <td data-label="Name">
            <RouterLink :to="`/docker/networks/${network.id}`">{{ network.name }}</RouterLink>
            <span v-if="network.internal" class="muted"> (internal)</span>
          </td>
          <td data-label="Network ID" class="mono">{{ shortId(network.id) }}</td>
          <td data-label="Driver">{{ network.driver }}</td>
          <td data-label="Scope">{{ network.scope }}</td>
          <td data-label="Subnet" class="mono">
            <div v-for="subnet in network.subnets" :key="subnet.subnet">
              {{ subnet.subnet }}
              <span v-if="subnet.gateway" class="muted">via {{ subnet.gateway }}</span>
            </div>
          </td>
          <td data-label="Containers" :class="{ muted: !network.containers.length }">
            {{ network.containers.join(', ') || '-' }}
          </td>
          <td data-label="Created" class="muted">{{ formatRelativeTime(network.created) }}</td>
        </tr>
        <tr v-if="sorted.length === 0">
          <td colspan="7" class="muted">No networks</td>
        </tr>
      </tbody>
    </table>
    <LoaderBlock v-else-if="!error" />
  </div>
</template>
