<script setup lang="ts">
import { ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  dockerContainersAction,
  inspectDockerContainer,
  type DockerContainerAction,
  type DockerInspect,
} from '@/api/docker/docker'
import { shortId } from '@/utils/docker'
import { formatDate } from '@/utils/time'
import { useAction } from '@/utils/hooks'
import InspectDetails from '@/components/docker/InspectDetails.vue'
import ContainerLogs from '@/components/docker/ContainerLogs.vue'
import PropertyList, { type Property } from '@/components/PropertyList.vue'
import ErrorMessage from '@/components/ErrorMessage.vue'

const route = useRoute()
const router = useRouter()
const id = route.params.id as string
const logs = ref(false)
const { pending, error, run } = useAction()

function general(data: DockerInspect): Property[] {
  const state = data.State ?? {}
  return [
    ['ID', data.Id],
    ['Image', data.Config?.Image],
    ['Image ID', shortId(data.Image ?? '')],
    ['Status', state.Status],
    ['Exit code', state.Running ? undefined : state.ExitCode],
    ['Error', state.Error],
    ['Health', state.Health?.Status],
    ['Created', formatDate(data.Created)],
    ['Started', formatDate(state.StartedAt)],
    ['Finished', state.Running ? undefined : formatDate(state.FinishedAt)],
    ['Command', [data.Path, ...(data.Args ?? [])].filter(Boolean).join(' ')],
    ['Working dir', data.Config?.WorkingDir],
    ['User', data.Config?.User],
    ['Restart policy', data.HostConfig?.RestartPolicy?.Name],
    ['Network mode', data.HostConfig?.NetworkMode],
  ]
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
  return Object.entries(networks).map(([name, n]) => [
    name,
    [
      n.IPAddress && `IP ${n.IPAddress}/${n.IPPrefixLen}`,
      n.Gateway && `Gateway ${n.Gateway}`,
      n.MacAddress && `MAC ${n.MacAddress}`,
      n.Aliases?.length && `Aliases ${n.Aliases.join(', ')}`,
    ].filter(Boolean) as string[],
  ])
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
    :title="`Container ${id.slice(0, 12)}`"
    back="/docker/containers"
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

    <template #default="{ data }">
      <ErrorMessage :error="error" @dismiss="error = undefined" />
      <h3 class="name">{{ data.Name?.replace(/^\//, '') }}</h3>
      <nav class="tab-strip" aria-label="Container" :style="{ '--active': Number(logs) }">
        <button :aria-pressed="!logs" @click="logs = false">Details</button>
        <button :aria-pressed="logs" @click="logs = true">Logs</button>
      </nav>
      <ContainerLogs
        v-if="logs"
        :id="id"
        :running="!!data.State?.Running"
        :tty="!!data.Config?.Tty"
      />
      <template v-else>
        <section>
          <PropertyList :items="general(data)" />
        </section>
        <section v-if="ports(data).length">
          <h4>Ports</h4>
          <PropertyList :items="ports(data)" />
        </section>
        <section v-if="mounts(data).length">
          <h4>Mounts</h4>
          <PropertyList :items="mounts(data)" />
        </section>
        <section v-if="networks(data).length">
          <h4>Networks</h4>
          <PropertyList :items="networks(data)" />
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
    </template>
  </InspectDetails>
</template>

<style scoped>
.name {
  overflow-wrap: anywhere;
}
.tab-strip {
  max-width: 240px;
  margin: 8px 0 16px;
}
.tab-strip button {
  border: none;
  background: transparent;
  color: var(--secondary-text-color);
}
.tab-strip button:hover:enabled {
  background: var(--hover-bg-color);
}
.tab-strip button[aria-pressed='true'] {
  color: var(--accent-text-color);
  font-weight: 600;
}
@media (max-width: 700px) {
  .tab-strip {
    max-width: none;
  }
}
</style>
