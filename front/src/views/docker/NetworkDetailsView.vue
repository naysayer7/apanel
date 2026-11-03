<script setup lang="ts">
import { useRoute } from 'vue-router'
import { inspectDockerNetwork, type DockerInspect } from '@/api/docker/docker'
import { shortId } from '@/utils/docker'
import { formatDate } from '@/utils/time'
import InspectDetails from '@/components/docker/InspectDetails.vue'
import PropertyList, { type Property } from '@/components/PropertyList.vue'

const route = useRoute()
const id = route.params.id as string

function general(data: DockerInspect): Property[] {
  return [
    ['Name', data.Name],
    ['ID', data.Id],
    ['Driver', data.Driver],
    ['Scope', data.Scope],
    ['Created', formatDate(data.Created)],
    ['Internal', data.Internal],
    ['Attachable', data.Attachable],
    ['IPv6', data.EnableIPv6],
    [
      'Subnets',
      (data.IPAM?.Config ?? []).map((c: DockerInspect) =>
        [c.Subnet, c.Gateway && `gateway ${c.Gateway}`, c.IPRange && `range ${c.IPRange}`]
          .filter(Boolean)
          .join(', '),
      ),
    ],
  ]
}

// Docker lists attached containers only for running containers
function containers(data: DockerInspect): Property[] {
  const containers: Record<string, DockerInspect> = data.Containers ?? {}
  return Object.entries(containers).map(([id, c]) => [
    c.Name || shortId(id),
    [c.IPv4Address, c.IPv6Address, c.MacAddress].filter(Boolean).join('  '),
  ])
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
    :title="`Network ${shortId(id)}`"
    back="/docker/networks"
    :fetch="() => inspectDockerNetwork(id)"
    :event-types="['network', 'container']"
  >
    <template #default="{ data }">
      <section>
        <PropertyList :items="general(data)" />
      </section>
      <section v-if="containers(data).length">
        <h4>Connected containers</h4>
        <PropertyList :items="containers(data)" />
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
