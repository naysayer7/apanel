<script setup lang="ts">
import { reactive } from 'vue'
import { dockerContainersAction, type DockerContainerAction } from '@/api/docker/docker'
import { useAction } from '@/utils/hooks'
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
</script>

<template>
  <ErrorMessage
    :error="error ?? dockerStore.error"
    @dismiss="error = dockerStore.error = undefined"
  />
  <table v-if="dockerStore.containers" class="data-table">
    <thead>
      <tr>
        <th class="narrow"></th>
        <th class="narrow"></th>
        <th>Name</th>
        <th>Image</th>
        <th>Status</th>
        <th>Ports</th>
        <th>Created</th>
        <th></th>
      </tr>
    </thead>
    <template v-for="[project, containerIds] in dockerStore.composeMap" :key="project">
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
        :containers="containerIds.map((id) => dockerStore.containers![id]!)"
        :pending-ids="pendingIds"
        @action="onAction"
      />
    </template>
    <tbody v-if="dockerStore.composeMap.size === 0">
      <tr>
        <td colspan="8" class="muted">No containers</td>
      </tr>
    </tbody>
  </table>
  <LoaderBlock v-else-if="!dockerStore.error" message="Loading containers..." />
</template>

<style scoped>
.narrow {
  width: 24px;
}
</style>
