<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  downloadUrl,
  joinPath,
  listFiles,
  uploadFiles,
  type FileEntry,
  type Listing,
} from '@/api/files'
import type { ApiErrorResponse } from '@/api/client'
import { formatBytes } from '@/utils/string'
import { formatDate, formatRelativeTime } from '@/utils/time'
import ErrorMessage from '@/components/ErrorMessage.vue'
import LoaderBlock from '@/components/LoaderBlock.vue'

type SortKey = 'name' | 'size' | 'modified'

const route = useRoute()
const router = useRouter()

const listing = ref<Listing>()
const error = ref<ApiErrorResponse>()
const loading = ref(false)
const showHidden = ref(false)
const sortKey = ref<SortKey>('name')
const sortDesc = ref(false)
const pathInput = ref('')

const upload = ref<{ count: number; progress: number; controller: AbortController }>()
const uploadMessage = ref('')
const dragging = ref(false)
const fileInput = ref<HTMLInputElement>()

/** The directory is kept in the URL, so that back/forward and reloads work */
const currentPath = computed(() => (typeof route.query.path === 'string' ? route.query.path : ''))

async function load() {
  loading.value = true
  try {
    listing.value = await listFiles(currentPath.value)
    error.value = undefined
    pathInput.value = listing.value.path
  } catch (e) {
    error.value = e as ApiErrorResponse
    pathInput.value = currentPath.value
  } finally {
    loading.value = false
  }
}

watch(currentPath, load, { immediate: true })

function open(path: string) {
  uploadMessage.value = ''
  router.push({ query: { ...route.query, path } })
}

function openInput() {
  const path = pathInput.value.trim()
  if (path) open(path)
}

/** Path segments for the breadcrumb, each with the path it leads to */
const crumbs = computed(() => {
  const path = listing.value?.path ?? ''
  const result = [{ name: '/', path: '/' }]
  let current = ''
  for (const part of path.split('/').filter(Boolean)) {
    current += '/' + part
    result.push({ name: part, path: current })
  }
  return result
})

function isDir(e: FileEntry): boolean {
  return e.type === 'dir' || (e.type === 'symlink' && e.targetType === 'dir')
}

function canDownload(e: FileEntry): boolean {
  const type = e.type === 'symlink' ? e.targetType : e.type
  return type === 'file' || type === 'dir'
}

const entries = computed(() => {
  const list = (listing.value?.entries ?? []).filter(
    (e) => showHidden.value || !e.name.startsWith('.'),
  )
  const direction = sortDesc.value ? -1 : 1
  return [...list].sort((a, b) => {
    // Directories stay on top in every order
    if (isDir(a) !== isDir(b)) return isDir(a) ? -1 : 1
    let order = 0
    if (sortKey.value === 'size') order = a.size - b.size
    else if (sortKey.value === 'modified') order = Date.parse(a.modified) - Date.parse(b.modified)
    return (
      order * direction || a.name.localeCompare(b.name) * (sortKey.value === 'name' ? direction : 1)
    )
  })
})

const hiddenCount = computed(
  () => (listing.value?.entries ?? []).filter((e) => e.name.startsWith('.')).length,
)

function sortBy(key: SortKey) {
  if (sortKey.value === key) {
    sortDesc.value = !sortDesc.value
  } else {
    sortKey.value = key
    // Largest and newest first, names from A
    sortDesc.value = key !== 'name'
  }
}

function sortArrow(key: SortKey) {
  return sortKey.value === key ? (sortDesc.value ? '▼' : '▲') : ''
}

async function startUpload(files: File[]) {
  const dir = listing.value?.path
  if (!dir || files.length === 0 || upload.value) return
  uploadMessage.value = ''

  const existing = new Set(listing.value?.entries.map((e) => e.name))
  const conflicts = files.filter((f) => existing.has(f.name)).map((f) => f.name)
  if (conflicts.length && !confirm(`Replace ${conflicts.join(', ')} in ${dir}?`)) return

  const controller = new AbortController()
  upload.value = { count: files.length, progress: 0, controller }
  try {
    const result = await uploadFiles(
      dir,
      files,
      conflicts.length > 0,
      (progress) => {
        if (upload.value) upload.value.progress = progress
      },
      controller.signal,
    )
    uploadMessage.value = `Uploaded ${result.saved.length} file${result.saved.length === 1 ? '' : 's'}`
  } catch (e) {
    error.value = e as ApiErrorResponse
  } finally {
    upload.value = undefined
    // Some files may have been saved before a failure
    load()
  }
}

function onFilesPicked(event: Event) {
  const input = event.target as HTMLInputElement
  startUpload([...(input.files ?? [])])
  input.value = ''
}

function onDrop(event: DragEvent) {
  dragging.value = false
  const items = [...(event.dataTransfer?.items ?? [])]
  // Folders can't be uploaded, a dropped folder looks like an empty file otherwise
  const folders = items.filter((item) => item.webkitGetAsEntry()?.isDirectory)
  const files = items
    .filter((item) => item.kind === 'file' && !item.webkitGetAsEntry()?.isDirectory)
    .map((item) => item.getAsFile())
    .filter((f): f is File => f !== null)
  if (folders.length) {
    uploadMessage.value = "Folders can't be uploaded, only files"
  }
  startUpload(files)
}

const permissionsHint =
  'Type, then read/write/execute for the owner, the group and everyone else. ' +
  's: setuid/setgid, t: sticky. Hover a value for its octal form'
</script>

<template>
  <div class="files">
    <div class="toolbar">
      <h2>Files</h2>
      <form class="path" @submit.prevent="openInput">
        <input v-model="pathInput" type="text" spellcheck="false" aria-label="Path" />
      </form>
      <button class="secondary" :disabled="!listing?.parent" @click="open(listing!.parent!)">
        Up
      </button>
      <button class="secondary" :disabled="loading" @click="load">Refresh</button>
      <button :disabled="!listing || !!upload" @click="fileInput?.click()">Upload</button>
      <input ref="fileInput" type="file" multiple hidden @change="onFilesPicked" />
    </div>

    <nav v-if="listing" class="crumbs">
      <template v-for="(crumb, i) in crumbs" :key="crumb.path">
        <span v-if="i > 1" class="muted">/</span>
        <a href="#" @click.prevent="open(crumb.path)">{{ crumb.name }}</a>
      </template>
      <label class="hidden-toggle">
        <input v-model="showHidden" type="checkbox" />
        Show hidden
        <span v-if="hiddenCount && !showHidden" class="muted">({{ hiddenCount }})</span>
      </label>
    </nav>

    <ErrorMessage :error="error" @dismiss="error = undefined" />

    <div v-if="upload" class="upload">
      <span>Uploading {{ upload.count }} file{{ upload.count === 1 ? '' : 's' }}...</span>
      <div class="bar"><div :style="{ width: `${upload.progress * 100}%` }"></div></div>
      <span class="mono">{{ Math.round(upload.progress * 100) }}%</span>
      <button class="secondary" @click="upload.controller.abort()">Cancel</button>
    </div>
    <div v-else-if="uploadMessage" class="muted">{{ uploadMessage }}</div>

    <div
      v-if="listing"
      :class="['drop-zone', { dragging }]"
      @dragover.prevent="dragging = !upload"
      @dragleave.self="dragging = false"
      @drop.prevent="onDrop"
    >
      <table class="data-table">
        <thead>
          <tr>
            <th class="sortable" @click="sortBy('name')">
              Name <span class="arrow">{{ sortArrow('name') }}</span>
            </th>
            <th class="sortable num" @click="sortBy('size')">
              Size <span class="arrow">{{ sortArrow('size') }}</span>
            </th>
            <th :title="permissionsHint">Permissions</th>
            <th title="Owner user and group">Owner</th>
            <th class="sortable" @click="sortBy('modified')">
              Modified <span class="arrow">{{ sortArrow('modified') }}</span>
            </th>
            <th></th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="e in entries" :key="e.name">
            <td class="name">
              <a
                v-if="isDir(e)"
                href="#"
                class="dir"
                @click.prevent="open(joinPath(listing.path, e.name))"
                >{{ e.name }}/</a
              >
              <span v-else :class="{ muted: e.type === 'other' }">{{ e.name }}</span>
              <span v-if="e.type === 'symlink'" class="muted">
                → {{ e.target }}
                <span v-if="!e.targetType" class="broken">(broken)</span>
              </span>
            </td>
            <td class="num mono">{{ isDir(e) ? '' : formatBytes(e.size) }}</td>
            <td class="mono" :title="e.mode">{{ e.permissions }}</td>
            <td>
              {{ e.user }}<span class="muted">:{{ e.group }}</span>
            </td>
            <td class="muted nowrap" :title="formatDate(e.modified)">
              {{ formatRelativeTime(e.modified) }}
            </td>
            <td>
              <div class="actions">
                <a
                  v-if="canDownload(e)"
                  :href="downloadUrl(joinPath(listing.path, e.name))"
                  :title="isDir(e) ? 'Download as .tar.gz, may be large' : 'Download'"
                  download
                  >{{ isDir(e) ? 'Download .tar.gz' : 'Download' }}</a
                >
              </div>
            </td>
          </tr>
          <tr v-if="entries.length === 0">
            <td colspan="6" class="muted">
              {{ hiddenCount ? 'Only hidden files here' : 'Empty directory' }}
            </td>
          </tr>
        </tbody>
      </table>
      <div class="drop-hint muted">Drop files here to upload them to {{ listing.path }}</div>
    </div>
    <LoaderBlock v-else-if="loading" />
  </div>
</template>

<style scoped>
.files {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.toolbar {
  display: flex;
  align-items: center;
  gap: 8px;
}

h2 {
  margin: 0 8px 0 0;
}

.path {
  flex: 1;
}

.path input {
  width: 100%;
  font-family: var(--monospace-font);
  background-color: var(--lighter-bg-color);
  color: var(--text-color);
  border: var(--border);
  border-radius: var(--border-radius);
  padding: 4px 8px;
}

.crumbs {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 4px;
}

.hidden-toggle {
  margin-left: auto;
}

.upload {
  display: flex;
  align-items: center;
  gap: 12px;
}

.bar {
  flex: 1;
  max-width: 400px;
  height: 8px;
  background-color: var(--lighter-bg-color);
  border: var(--border);
  border-radius: var(--border-radius);
  overflow: hidden;
}

.bar div {
  height: 100%;
  background-color: var(--primary-color);
  transition: width var(--transition-duration) linear;
}

.drop-zone {
  border: 2px dashed transparent;
  border-radius: var(--border-radius);
}

.drop-zone.dragging {
  border-color: var(--primary-color);
}

.drop-hint {
  display: none;
  padding: 8px;
  text-align: center;
}

.drop-zone.dragging .drop-hint {
  display: block;
}

.sortable {
  cursor: pointer;
  user-select: none;
}

.arrow {
  display: inline-block;
  width: 1em;
  font-size: 0.8em;
}

.name {
  word-break: break-all;
}

.dir {
  font-weight: bold;
}

.broken {
  color: var(--danger-color);
}

.num {
  text-align: right;
}

.nowrap {
  white-space: nowrap;
}

.muted {
  color: var(--secondary-text-color);
}
</style>
