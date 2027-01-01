<script setup lang="ts">
import { reactive, computed, ref, provide } from 'vue'
import { dockerContainersAction, type DockerContainerAction } from '@/api/docker/docker'
import SearchField from '../SearchField.vue'
import { getDockerCpu, type CpuSamples } from '@/api/docker/docker'
import { useAction, useInterval } from '@/utils/hooks'
import LoaderBlock from '../LoaderBlock.vue'
import ErrorMessage from '../ErrorMessage.vue'
import ProjectRow from './ProjectRow.vue'
import ContainerRow from './ContainerRow.vue'
import { NO_PROJECT, useDockerContainers } from '@/stores/docker-containers'

const dockerStore = useDockerContainers()
const { error, run } = useAction()
const pendingIds = reactive(new Set<string>())

async function onAction(action: DockerContainerAction, ids: string[]) {
  if (action === 'remove') {
    const names = ids.map((id) => dockerStore.containers?.[id]?.names[0]?.slice(1) ?? id)
    if (!confirm(`Remove ${names.join(', ')}? Running containers will be killed.`)) return
  }

  ids.forEach((id) => pendingIds.add(id))
  await run(() => dockerContainersAction(action, ids, action === 'remove'))
  ids.forEach((id) => pendingIds.delete(id))
}
const search = ref('')
const containers = computed(() => Object.values(dockerStore.containers ?? {}))
const running = computed(() => containers.value.filter((c) => c.state === 'running').length)
const groups = computed(() => {
  const query = search.value.trim().toLowerCase()
  return [...dockerStore.composeMap]
    .map(
      ([project, ids]) =>
        [
          project,
          ids.filter((id) => {
            const c = dockerStore.containers![id]!
            return [project, c.image, ...c.names, c.labels?.['com.docker.compose.service']].some(
              (value) => value?.toLowerCase().includes(query),
            )
          }),
        ] as const,
    )
    .filter(([, ids]) => ids.length)
})
const cpu = ref<Record<string, number>>({})
provide('cpu', cpu)
let previous: CpuSamples = {}
useInterval(
  async () => {
    const samples = await getDockerCpu().catch(() => ({}) as CpuSamples)
    const next: Record<string, number> = {}
    for (const [id, sample] of Object.entries(samples)) {
      const last = previous[id]
      if (!last || sample.total < last.total) continue
      const ms = Date.parse(sample.read) - Date.parse(last.read)
      // Docker reports cumulative nanoseconds. One fully busy core is 100%.
      if (ms > 0) next[id] = (sample.total - last.total) / ms / 10000
    }
    previous = samples
    cpu.value = next
  },
  3000,
  true,
)
</script>

<template>
  <div class="toolbar">
    <SearchField v-model="search" placeholder="Container or image..." /><span class="muted"
      >{{ containers.length }} containers · {{ running }} running ·
      {{ containers.length - running }} stopped</span
    >
  </div>
  <ErrorMessage
    :error="error ?? dockerStore.error"
    @dismiss="error = dockerStore.error = undefined"
  />
  <table v-if="dockerStore.containers" class="data-table compact">
    <thead>
      <tr>
        <th class="narrow"></th>
        <th class="narrow"></th>
        <th>Name<span class="image-label"> / Image</span></th>
        <th>Image</th>
        <th>Status</th>
        <th class="num">CPU</th>
        <th>Ports</th>
        <th>Created</th>
        <th class="num">Actions</th>
      </tr>
    </thead>
    <template v-for="[project, containerIds] in groups" :key="project">
      <tbody v-if="project === NO_PROJECT">
        <ContainerRow
          v-for="id in containerIds"
          :key="id"
          :container="dockerStore.containers[id]!"
          :pending="pendingIds.has(id)"
          @action="onAction"
        />
      </tbody>
      <ProjectRow
        v-else
        :project="project"
        :partial="containerIds.length !== dockerStore.composeMap.get(project)?.length"
        :containers="containerIds.map((id) => dockerStore.containers![id]!)"
        :pending-ids="pendingIds"
        @action="onAction"
      />
    </template>
    <tbody v-if="groups.length === 0">
      <tr>
        <td colspan="9" class="muted">No containers</td>
      </tr>
    </tbody>
  </table>
  <LoaderBlock v-else-if="!dockerStore.error" message="Loading containers..." />
</template>

<style scoped>
.toolbar {
  justify-content: space-between;
}
.toolbar label {
  width: 260px;
}
table :deep(td:nth-child(-n + 2)),
.narrow {
  padding: 0 2px;
  text-align: right;
}
table :deep(.port) {
  white-space: normal;
}
.image-label {
  display: none;
}
@media (width > 700px) {
  /* Let each tbody clip its rows while sharing column widths with the header. */
  table {
    display: grid;
    grid-template-columns: 24px 24px 1.2fr 1.5fr 1fr 138px 1fr 0.9fr max-content;
    border-bottom: none;
  }
  table :deep(:is(thead, tbody, tr)) {
    display: grid;
    grid-template-columns: subgrid;
    grid-column: 1 / -1;
    align-content: start;
  }
  table :deep(:is(th, td)) {
    align-content: center;
  }
  table :deep(td) {
    min-height: 36px;
    height: auto;
    overflow-wrap: anywhere;
  }
  table :deep(td[colspan]) {
    grid-column: 1 / -1;
  }
}
@media (700px < width <= 1150px) {
  table {
    grid-template-columns: 24px 20px 1.2fr 1.2fr 1.2fr 60px 1fr 0.9fr max-content;
  }
  table :deep(tr :is(th, td):nth-child(n + 3)) {
    padding-inline: 4px;
  }
  table :deep(.row-buttons button) {
    padding-inline: 4px;
  }
}
@media (max-width: 700px) {
  .toolbar label {
    width: 100%;
  }
  table {
    --columns: minmax(0, 1fr) 26% 52px 42px;
    --row-height: 66px;
  }
  .image-label {
    display: inline;
  }
  table th:is(:first-child, :nth-child(2), :nth-child(4), :nth-child(n + 7)) {
    display: none;
  }
  table :deep(tr td:nth-child(n)) {
    height: auto;
    min-width: 0;
    padding: 0 3px 0 0;
    text-align: left;
  }
  table :deep(tr:not(.project) td:nth-child(-n + 2):not([colspan])),
  table :deep(td:nth-child(8)),
  table :deep(.project td:is(:nth-child(4), :nth-child(7))) {
    display: none;
  }
  table :deep(td:nth-child(4)) {
    grid-column: 1;
    grid-row: 2;
    font-size: 11px;
  }
  table :deep(td:nth-child(7)) {
    grid-column: 2;
    grid-row: 2;
    font-size: 11px;
  }
  table :deep(td:nth-child(9)) {
    grid-column: -2;
    grid-row: 1/3;
  }
  table :deep(td:nth-child(6)) {
    grid-column: -3;
    grid-row: 1/3;
    text-align: right;
  }
  table :deep(td:nth-child(3)) {
    font-size: 13px;
    font-weight: 500;
  }
  table :deep(.project) {
    grid-template-columns: 26px 13px minmax(0, 1fr) 26% 52px 42px;
    min-height: 50px;
    padding-block: 2px;
    row-gap: 0;
  }
  table :deep(.project td) {
    grid-row: 1/3;
  }
  table :deep(.project td:first-child button) {
    width: 34px;
    margin-left: -9px;
  }
  table :deep(.nested),
  table :deep(.nested + td) {
    margin-left: 18px;
  }
}
</style>
