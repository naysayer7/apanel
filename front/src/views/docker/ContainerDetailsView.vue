<script setup lang="ts">
import { mobile } from '@/utils/mobile'
import { ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  dockerContainersAction,
  inspectDockerContainer,
  type DockerContainerAction,
  type DockerInspect,
} from '@/api/docker/docker'
import { shortId } from '@/utils/docker'
import DetailTabs from '@/components/DetailTabs.vue'
import { formatDate, formatDuration } from '@/utils/time'
import { useAction, useInterval } from '@/utils/hooks'
import InspectDetails from '@/components/docker/InspectDetails.vue'
import ContainerLogs from '@/components/docker/ContainerLogs.vue'
import PropertyList, { type Property } from '@/components/PropertyList.vue'
import ErrorMessage from '@/components/ErrorMessage.vue'

const route = useRoute()
const router = useRouter()
const id = route.params.id as string
const logs = ref(false)
const { pending, error, run } = useAction()

const now = ref(Date.now())
useInterval(() => (now.value = Date.now()), 30000)

function imagePath(data: DockerInspect) {
  return data.Image ? '/docker/images/' + encodeURIComponent(data.Image) : undefined
}

function uptime(data: DockerInspect) {
  const start = Date.parse(data.State?.StartedAt)
  return start > 0 && data.State?.Running
    ? formatDuration(Math.max(0, (now.value - start) / 1000))
    : '—'
}
function general(data: DockerInspect): Property[] {
  const state = data.State ?? {}
  const items: Property[] = [['ID', data.Id]]
  if (mobile.value) items.push(['Image', data.Config?.Image, imagePath(data)])
  items.push(['Image ID', shortId(data.Image ?? '')])
  if (!state.Running) items.push(['Exit code', state.ExitCode])
  if (state.Error) items.push(['Error', state.Error])
  items.push(['Created', formatDate(data.Created)], ['Started', formatDate(state.StartedAt)])
  if (!state.Running) items.push(['Finished', formatDate(state.FinishedAt)])
  items.push(
    ['Command', [data.Path, ...(data.Args ?? [])].filter(Boolean).join(' ')],
    ['Working dir', data.Config?.WorkingDir],
    ['User', data.Config?.User],
  )
  if (mobile.value) items.push(['Restart policy', data.HostConfig?.RestartPolicy?.Name])
  return items
}

function ports(data: DockerInspect): Property[] {
  const ports: Record<string, { HostIp: string; HostPort: string }[] | null> =
    data.NetworkSettings?.Ports ?? {}
  return Object.entries(ports).map(([port, bindings]) => [
    port,
    bindings?.map((b) => `${b.HostIp || '0.0.0.0'}:${b.HostPort}`) ?? ['Not published'],
  ])
}

function mounts(data: DockerInspect): Property[] {
  return (data.Mounts ?? []).map((m: DockerInspect) => [
    m.Destination,
    `${m.Type}: ${m.Name || m.Source}${m.RW ? '' : ' (read-only)'}`,
  ])
}

function networks(data: DockerInspect): Property[] {
  const networks: Record<string, DockerInspect> = data.NetworkSettings?.Networks ?? {}
  const mode = data.HostConfig?.NetworkMode
  const items: Property[] = []
  if (mode) items.push(['Network mode', mode])
  for (const [name, n] of Object.entries(networks)) {
    const link = n.NetworkID ? '/docker/networks/' + encodeURIComponent(n.NetworkID) : undefined
    if (Object.keys(networks).length === 1 && mode === name) {
      items[0] = ['Network mode', name, link]
      if (n.IPAddress) items.push(['IP address', n.IPAddress + '/' + n.IPPrefixLen])
      if (n.Gateway) items.push(['Gateway', n.Gateway])
      if (n.MacAddress) items.push(['MAC address', n.MacAddress])
      if (n.Aliases?.length) items.push(['Aliases', n.Aliases.join(', ')])
    } else {
      items.push([
        name,
        [
          n.IPAddress && `IP ${n.IPAddress}/${n.IPPrefixLen}`,
          n.Gateway && `Gateway ${n.Gateway}`,
          n.MacAddress && `MAC ${n.MacAddress}`,
          n.Aliases?.length && `Aliases ${n.Aliases.join(', ')}`,
        ].filter(Boolean) as string[],
        link,
      ])
    }
  }
  return items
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

async function action(data: DockerInspect, action: DockerContainerAction) {
  if (
    action === 'remove' &&
    !confirm(`Remove ${data.Name?.slice(1)}? Running containers will be killed.`)
  )
    return
  await run(() => dockerContainersAction(action, [id], action === 'remove'))
  if (action === 'remove' && !error.value) router.push('/docker/containers')
}
</script>

<template>
  <InspectDetails
    :title="(data) => data.Name?.replace(/^\//, '') || shortId(id)"
    back="Containers"
    :fetch="() => inspectDockerContainer(id)"
    :event-types="['container']"
    :hide-raw="logs"
  >
    <template #actions="{ data }">
      <button v-if="data.State?.Running" :disabled="pending" @click="action(data, 'stop')">
        Stop
      </button>
      <button v-else :disabled="pending" @click="action(data, 'start')">Start</button>
      <button class="secondary" :disabled="pending" @click="action(data, 'restart')">
        Restart
      </button>
      <button class="danger" :disabled="pending" @click="action(data, 'remove')">Remove</button>
    </template>

    <template #tabs>
      <DetailTabs v-model="logs" aria-label="Container" />
    </template>
    <template #default="{ data }">
      <ErrorMessage :error="error" @dismiss="error = undefined" />
      <ContainerLogs
        v-if="logs"
        :id="id"
        :running="!!data.State?.Running"
        :tty="!!data.Config?.Tty"
      />
      <template v-else>
        <dl class="overview">
          <div>
            <dt>Status</dt>
            <dd class="status dot" :class="{ good: data.State?.Running }">
              {{ data.State?.Status || '—' }}
            </dd>
          </div>
          <div v-if="data.State?.Health">
            <dt>Health</dt>
            <dd class="status dot" :class="{ good: data.State.Health.Status === 'healthy' }">
              {{ data.State.Health.Status }}
            </dd>
          </div>
          <div v-if="data.State?.Running">
            <dt>Uptime</dt>
            <dd>{{ uptime(data) }}</dd>
          </div>
          <template v-if="!mobile">
            <div>
              <dt>Image</dt>
              <dd>
                <RouterLink v-if="data.Image" :to="imagePath(data)!">{{
                  data.Config?.Image || shortId(data.Image)
                }}</RouterLink
                ><template v-else>{{ data.Config?.Image || '—' }}</template>
              </dd>
            </div>
            <div>
              <dt>Restart policy</dt>
              <dd>{{ data.HostConfig?.RestartPolicy?.Name || '—' }}</dd>
            </div>
          </template>
        </dl>
        <div class="columns">
          <div class="stack">
            <PropertyList title="Configuration" :items="general(data)" />
            <PropertyList title="Ports" :items="ports(data)" />
            <PropertyList title="Mounts" :items="mounts(data)" />
          </div>
          <div class="stack">
            <PropertyList title="Networks" :items="networks(data)" />
            <PropertyList title="Environment" :items="env(data)" />
            <PropertyList title="Labels" :items="labels(data)" />
          </div>
        </div>
      </template>
    </template>
  </InspectDetails>
</template>
