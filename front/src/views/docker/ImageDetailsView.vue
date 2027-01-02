<script setup lang="ts">
import { mobile } from '@/utils/mobile'
import { useRoute } from 'vue-router'
import { getDockerImages, inspectDockerImage, type DockerInspect } from '@/api/docker/docker'
import { useDockerResource, shortId } from '@/utils/docker'
import { formatRelativeTime, formatDate } from '@/utils/time'
import { formatBytes } from '@/utils/string'
import InspectDetails from '@/components/docker/InspectDetails.vue'
import PropertyList, { type Property } from '@/components/PropertyList.vue'

const route = useRoute()
const id = route.params.id as string

const { data: summary } = useDockerResource(
  async () => (await getDockerImages()).find((image) => image.id === id),
  ['image', 'container'],
)
function general(data: DockerInspect): Property[] {
  return [
    ['ID', data.Id],
    ['Tags', data.RepoTags ?? []],
    ['Digests', data.RepoDigests ?? []],
    ['Created', formatDate(data.Created)],
    ['Author', data.Author],
  ]
}
function configuration(data: DockerInspect): Property[] {
  const config = data.Config ?? {}
  return [
    ['Entrypoint', config.Entrypoint?.join(' ')],
    ['Command', config.Cmd?.join(' ')],
    ['Working dir', config.WorkingDir],
    ['User', config.User],
    ['Exposed ports', Object.keys(config.ExposedPorts ?? {})],
    ['Volumes', Object.keys(config.Volumes ?? {})],
  ]
}

function env(data: DockerInspect): Property[] {
  return (data.Config?.Env ?? []).map((line: string) => {
    const eq = line.indexOf('=')
    return eq === -1 ? [line, ''] : [line.slice(0, eq), line.slice(eq + 1)]
  })
}

function labels(data: DockerInspect): Property[] {
  return Object.entries((data.Config?.Labels ?? {}) as Record<string, string>)
}
</script>

<template>
  <InspectDetails
    :title="(data) => data.RepoTags?.[0] || shortId(id)"
    back="Images"
    :fetch="() => inspectDockerImage(id)"
    :event-types="['image']"
  >
    <template #default="{ data }">
      <dl class="overview">
        <div>
          <dt>Size</dt>
          <dd>{{ formatBytes(data.Size ?? 0) }}</dd>
        </div>
        <div>
          <dt>Platform</dt>
          <dd>{{ [data.Os, data.Architecture, data.Variant].filter(Boolean).join('/') || '—' }}</dd>
        </div>
        <div>
          <dt>Layers</dt>
          <dd>{{ data.RootFS?.Layers?.length ?? '—' }}</dd>
        </div>
        <template v-if="!mobile">
          <div>
            <dt>Created</dt>
            <dd>{{ formatRelativeTime(data.Created) }}</dd>
          </div>
          <div v-if="summary">
            <dt>Used by</dt>
            <dd>
              {{ summary.containers.length }}
              {{ summary.containers.length === 1 ? 'container' : 'containers' }}
            </dd>
          </div>
        </template>
      </dl>
      <PropertyList title="Image information" :items="general(data)" />
      <div class="columns">
        <PropertyList title="Configuration" :items="configuration(data)" />
        <div class="stack">
          <PropertyList title="Environment" :items="env(data)" />
          <PropertyList title="Labels" :items="labels(data)" />
        </div>
      </div>
    </template>
  </InspectDetails>
</template>
