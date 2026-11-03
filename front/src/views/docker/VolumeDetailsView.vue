<script setup lang="ts">
import { useRoute } from 'vue-router'
import { inspectDockerVolume, type DockerInspect } from '@/api/docker/docker'
import { formatDate } from '@/utils/docker'
import InspectDetails from '@/components/docker/InspectDetails.vue'
import PropertyList, { type Property } from '@/components/PropertyList.vue'

const route = useRoute()
const name = route.params.name as string

function general(data: DockerInspect): Property[] {
  return [
    ['Name', data.Name],
    ['Driver', data.Driver],
    ['Mountpoint', data.Mountpoint],
    ['Scope', data.Scope],
    ['Created', data.CreatedAt ? formatDate(data.CreatedAt) : undefined],
  ]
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
    :title="`Volume ${name}`"
    back="/docker/volumes"
    :fetch="() => inspectDockerVolume(name)"
    :event-types="['volume']"
  >
    <template #default="{ data }">
      <section>
        <PropertyList :items="general(data)" />
      </section>
      <section v-if="options(data).length">
        <h4>Options</h4>
        <PropertyList :items="options(data)" />
      </section>
      <section v-if="labels(data).length">
        <h4>Labels</h4>
        <PropertyList :items="labels(data)" />
      </section>
    </template>
  </InspectDetails>
</template>
