<script setup lang="ts">
import { computed, ref } from 'vue'
import {
  getDockerImages,
  pruneDockerImages,
  removeDockerImages,
  type DockerImageSummary,
} from '@/api/docker/docker'
import { shortId, splitImageRef, useDockerResource } from '@/utils/docker'
import { formatRelativeTime } from '@/utils/time'
import { useAction } from '@/utils/hooks'
import { formatBytes } from '@/utils/string'
import ErrorMessage from '@/components/ErrorMessage.vue'
import LoaderBlock from '@/components/LoaderBlock.vue'

interface ImageRow {
  /** What to remove: the tag if the image has one, the image itself otherwise */
  ref: string
  repository: string
  tag: string
  image: DockerImageSummary
}

const { data: images, error } = useDockerResource(getDockerImages, ['image', 'container'])
const { pending, run } = useAction(error)
const message = ref('')

/** One row per tag, like `docker images` */
const rows = computed(() => {
  const rows: ImageRow[] = []
  for (const image of images.value ?? []) {
    if (image.repoTags.length === 0) {
      const repository = image.repoDigests[0]?.split('@')[0] ?? '<none>'
      rows.push({ ref: image.id, repository, tag: '<none>', image })
    }
    for (const tag of image.repoTags) {
      const [repository, tagName] = splitImageRef(tag)
      rows.push({ ref: tag, repository, tag: tagName, image })
    }
  }
  return rows.sort((a, b) => a.repository.localeCompare(b.repository) || a.tag.localeCompare(b.tag))
})

const totalSize = computed(() => (images.value ?? []).reduce((sum, image) => sum + image.size, 0))

// Images in use are never removed with force: Podman would remove their containers too
async function remove(row: ImageRow) {
  if (!confirm(`Remove ${row.ref}?`)) return
  message.value = ''
  await run(() => removeDockerImages([row.ref]))
}

async function prune(all: boolean) {
  const question = all
    ? 'Remove all images not used by any container?'
    : 'Remove all dangling (untagged) images?'
  if (!confirm(question)) return
  message.value = ''
  const report = await run(() => pruneDockerImages(all))
  if (report) {
    message.value = `Removed ${report.deleted} images, reclaimed ${formatBytes(report.spaceReclaimed)}`
  }
}
</script>

<template>
  <div>
    <div class="toolbar">
      <span class="muted">
        {{ images?.length ?? 0 }} images · {{ formatBytes(totalSize) }}
        <template v-if="message"> · {{ message }}</template>
      </span>
      <div class="buttons">
        <button class="secondary" :disabled="pending" @click="prune(false)">Prune dangling</button>
        <button class="danger" :disabled="pending" @click="prune(true)">Prune unused</button>
      </div>
    </div>

    <ErrorMessage :error="error" @dismiss="error = undefined" />

    <table v-if="images" class="data-table resources">
      <thead>
        <tr>
          <th>Repository</th>
          <th>Tag</th>
          <th>Image ID</th>
          <th>Created</th>
          <th>Size</th>
          <th>Used by</th>
          <th></th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="row in rows" :key="row.ref">
          <td data-label="Repository">
            <RouterLink :to="`/docker/images/${row.image.id}`">{{ row.repository }}</RouterLink>
          </td>
          <td data-label="Tag" :class="{ muted: !row.image.repoTags.length }">{{ row.tag }}</td>
          <td data-label="Image ID" class="mono">{{ shortId(row.image.id) }}</td>
          <td data-label="Created" class="muted">{{ formatRelativeTime(row.image.created) }}</td>
          <td data-label="Size">{{ formatBytes(row.image.size) }}</td>
          <td data-label="Used by" :class="{ muted: !row.image.containers.length }">
            {{ row.image.containers.join(', ') || 'Unused' }}
          </td>
          <td>
            <div class="actions">
              <button
                class="danger"
                :disabled="pending || row.image.containers.length > 0"
                :title="row.image.containers.length ? 'Used by containers' : undefined"
                @click="remove(row)"
              >
                Delete
              </button>
            </div>
          </td>
        </tr>
        <tr v-if="rows.length === 0">
          <td colspan="7" class="muted">No images</td>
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
</style>
