<script setup lang="ts">
import { mobile } from '@/utils/mobile'
import { useRoute } from 'vue-router'
import { formatBytes } from '@/utils/string'
import { useDockerResource } from '@/utils/docker'
import { getDockerVolumes, inspectDockerVolume, type DockerInspect } from '@/api/docker/docker'
import { formatRelativeTime, formatDate } from '@/utils/time'
import InspectDetails from '@/components/docker/InspectDetails.vue'
import PropertyList, { type Property } from '@/components/PropertyList.vue'

const route = useRoute()
const name = route.params.name as string

const { data: summary } = useDockerResource(
  async () => (await getDockerVolumes()).find((volume) => volume.name === name),
  ['volume', 'container'],
)
function general(data: DockerInspect): Property[] {
  const items: Property[] = [
    ['Name', data.Name],
    ['Mountpoint', data.Mountpoint],
    ['Created', data.CreatedAt ? formatDate(data.CreatedAt) : undefined],
  ]
  if (mobile.value && summary.value) items.push(['Used by', summary.value.containers])
  return items
}

function options(data: DockerInspect): Property[] {
  return Object.entries((data.Options ?? {}) as Record<string, string>)
}

function labels(data: DockerInspect): Property[] {
  return Object.entries((data.Labels ?? {}) as Record<string, string>)
}
</script>

<template>
  <InspectDetails
    :title="(data) => data.Name || name"
    back="Volumes"
    :fetch="() => inspectDockerVolume(name)"
    :event-types="['volume']"
  >
    <template #default="{ data }">
      <dl class="overview">
        <div>
          <dt>Size</dt>
          <dd>{{ summary && summary.size >= 0 ? formatBytes(summary.size) : '—' }}</dd>
        </div>
        <div>
          <dt>Driver</dt>
          <dd>{{ data.Driver }}</dd>
        </div>
        <div>
          <dt>Scope</dt>
          <dd>{{ data.Scope }}</dd>
        </div>
        <template v-if="!mobile">
          <div>
            <dt>Created</dt>
            <dd>{{ formatRelativeTime(data.CreatedAt) }}</dd>
          </div>
          <div v-if="summary">
            <dt>Used by</dt>
            <dd>{{ summary.containers.join(', ') || 'Unused' }}</dd>
          </div>
        </template>
      </dl>
      <PropertyList title="Storage" :items="general(data)" />
      <div class="columns">
        <PropertyList title="Options" :items="options(data)" />
        <PropertyList title="Labels" :items="labels(data)" />
      </div>
    </template>
  </InspectDetails>
</template>
