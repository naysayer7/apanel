<script setup lang="ts">
import { useRoute } from 'vue-router'
import { inspectDockerImage, type DockerInspect } from '@/api/docker/docker'
import { shortId } from '@/utils/docker'
import { formatDate } from '@/utils/time'
import { formatBytes } from '@/utils/string'
import InspectDetails from '@/components/docker/InspectDetails.vue'
import PropertyList, { type Property } from '@/components/PropertyList.vue'

const route = useRoute()
const id = route.params.id as string

function general(data: DockerInspect): Property[] {
  const config = data.Config ?? {}
  return [
    ['ID', data.Id],
    ['Tags', data.RepoTags ?? []],
    ['Digests', data.RepoDigests ?? []],
    ['Created', formatDate(data.Created)],
    ['Size', formatBytes(data.Size ?? 0)],
    ['Platform', [data.Os, data.Architecture, data.Variant].filter(Boolean).join('/')],
    ['Author', data.Author],
    ['Entrypoint', config.Entrypoint?.join(' ')],
    ['Command', config.Cmd?.join(' ')],
    ['Working dir', config.WorkingDir],
    ['User', config.User],
    ['Exposed ports', Object.keys(config.ExposedPorts ?? {})],
    ['Volumes', Object.keys(config.Volumes ?? {})],
    ['Layers', data.RootFS?.Layers?.length],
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
    :title="`Image ${shortId(id)}`"
    back="/docker/images"
    :fetch="() => inspectDockerImage(id)"
    :event-types="['image']"
  >
    <template #default="{ data }">
      <section>
        <PropertyList :items="general(data)" />
      </section>
      <section v-if="env(data).length">
        <h4>Environment</h4>
        <PropertyList :items="env(data)" />
      </section>
      <section v-if="labels(data).length">
        <h4>Labels</h4>
        <PropertyList :items="labels(data)" />
      </section>
    </template>
  </InspectDetails>
</template>
