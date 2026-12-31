<script setup lang="ts">
import { computed, ref } from 'vue'
import {
  getDockerVolumes,
  pruneDockerVolumes,
  removeDockerVolumes,
  type DockerVolumeSummary,
} from '@/api/docker/docker'
import { useDockerResource } from '@/utils/docker'
import { formatRelativeTime } from '@/utils/time'
import { useAction } from '@/utils/hooks'
import { formatBytes } from '@/utils/string'
import ErrorMessage from '@/components/ErrorMessage.vue'
import LoaderBlock from '@/components/LoaderBlock.vue'

const { data: volumes, error } = useDockerResource(getDockerVolumes, ['volume', 'container'])
const { pending, run } = useAction(error)
const message = ref('')

const sorted = computed(() =>
  [...(volumes.value ?? [])].sort((a, b) => a.name.localeCompare(b.name)),
)

// Volumes in use are never removed with force: Podman would remove their containers too
async function remove(volume: DockerVolumeSummary) {
  if (!confirm(`Remove ${volume.name}? Its data will be lost.`)) return
  message.value = ''
  await run(() => removeDockerVolumes([volume.name]))
}

async function prune() {
  if (!confirm('Remove all volumes not used by any container? Their data will be lost.')) return
  message.value = ''
  const report = await run(pruneDockerVolumes)
  if (report) {
    message.value = `Removed ${report.deleted} volumes, reclaimed ${formatBytes(report.spaceReclaimed)}`
  }
}
</script>

<template>
  <div>
    <div class="toolbar">
      <span class="muted">
        {{ volumes?.length ?? 0 }} volumes
        <template v-if="message"> · {{ message }}</template>
      </span>
      <div class="buttons">
        <button class="danger" :disabled="pending" @click="prune">Prune unused</button>
      </div>
    </div>

    <ErrorMessage :error="error" @dismiss="error = undefined" />

    <table v-if="volumes" class="data-table resources">
      <thead>
        <tr>
          <th>Name</th>
          <th>Driver</th>
          <th>Size</th>
          <th>Used by</th>
          <th>Created</th>
          <th></th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="volume in sorted" :key="volume.name">
          <td data-label="Name" class="name">
            <RouterLink :to="`/docker/volumes/${encodeURIComponent(volume.name)}`">
              {{ volume.name }}
            </RouterLink>
          </td>
          <td data-label="Driver">{{ volume.driver }}</td>
          <td data-label="Size">{{ volume.size >= 0 ? formatBytes(volume.size) : '-' }}</td>
          <td data-label="Used by" :class="{ muted: !volume.containers.length }">
            {{ volume.containers.join(', ') || 'Unused' }}
          </td>
          <td data-label="Created" class="muted">
            {{ volume.createdAt ? formatRelativeTime(volume.createdAt) : '-' }}
          </td>
          <td>
            <div class="actions">
              <button
                class="danger"
                :disabled="pending || volume.containers.length > 0"
                :title="volume.containers.length ? 'Used by containers' : undefined"
                @click="remove(volume)"
              >
                Delete
              </button>
            </div>
          </td>
        </tr>
        <tr v-if="sorted.length === 0">
          <td colspan="6" class="muted">No volumes</td>
        </tr>
      </tbody>
    </table>
    <LoaderBlock v-else-if="!error" />
  </div>
</template>

<style scoped>
.toolbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 12px;
}

.buttons {
  display: flex;
  gap: 8px;
}

.muted {
  color: var(--secondary-text-color);
}

.name {
  word-break: break-all;
}
</style>
