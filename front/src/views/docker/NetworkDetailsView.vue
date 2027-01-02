<script setup lang="ts">
import { mobile } from '@/utils/mobile'
import { useRoute } from 'vue-router'
import { inspectDockerNetwork, type DockerInspect } from '@/api/docker/docker'
import { shortId } from '@/utils/docker'
import { formatDate } from '@/utils/time'
import InspectDetails from '@/components/docker/InspectDetails.vue'
import PropertyList, { type Property } from '@/components/PropertyList.vue'

const route = useRoute()
const id = route.params.id as string

function general(data: DockerInspect): Property[] {
  const items: Property[] = [
    ['Name', data.Name],
    ['ID', data.Id],
    ['Created', formatDate(data.Created)],
    ['Internal', data.Internal],
    ['Attachable', data.Attachable],
    ['IPv6', data.EnableIPv6],
  ]
  const subnets: DockerInspect[] = data.IPAM?.Config ?? []
  if (mobile.value || subnets.length > 1 || subnets[0]?.IPRange) {
    items.push([
      'Subnets',
      subnets.map((c) =>
        [c.Subnet, c.Gateway && `gateway ${c.Gateway}`, c.IPRange && `range ${c.IPRange}`]
          .filter(Boolean)
          .join(', '),
      ),
    ])
  }
  return items
}

// Docker lists attached containers only for running containers
function containers(data: DockerInspect): Property[] {
  const containers: Record<string, DockerInspect> = data.Containers ?? {}
  return Object.entries(containers).map(([id, c]) => [
    c.Name || shortId(id),
    [c.IPv4Address, c.IPv6Address, c.MacAddress].filter(Boolean).join(' · '),
    '/docker/containers/' + encodeURIComponent(id),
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
    :title="(data) => data.Name || shortId(id)"
    back="Networks"
    :fetch="() => inspectDockerNetwork(id)"
    :event-types="['network', 'container']"
  >
    <template #default="{ data }">
      <dl class="overview">
        <div>
          <dt>Driver</dt>
          <dd>{{ data.Driver }}</dd>
        </div>
        <div>
          <dt>Scope</dt>
          <dd>{{ data.Scope }}</dd>
        </div>
        <div>
          <dt>Containers</dt>
          <dd>{{ Object.keys(data.Containers ?? {}).length }}</dd>
        </div>
        <template v-if="!mobile">
          <div>
            <dt>Subnet</dt>
            <dd>{{ data.IPAM?.Config?.[0]?.Subnet || '—' }}</dd>
          </div>
          <div>
            <dt>Gateway</dt>
            <dd>{{ data.IPAM?.Config?.[0]?.Gateway || '—' }}</dd>
          </div>
        </template>
      </dl>
      <div class="columns">
        <PropertyList title="Configuration" :items="general(data)" />
        <div class="stack">
          <PropertyList title="Connected containers" :items="containers(data)" link-label />
          <PropertyList title="Options" :items="options(data)" />
        </div>
      </div>
      <PropertyList title="Labels" :items="labels(data)" />
    </template>
  </InspectDetails>
</template>
