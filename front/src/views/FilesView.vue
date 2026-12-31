<script setup lang="ts">
import RowActions from '@/components/RowActions.vue'
import { mobile } from '@/utils/mobile'
import {
  PhFolder,
  PhFolderOpen,
  PhFile,
  PhFileCode,
  PhFileText,
  PhFileImage,
  PhUploadSimple,
} from '@phosphor-icons/vue'
import { PhArrowsClockwise } from '@phosphor-icons/vue'
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  deleteFiles,
  downloadUrl,
  getDiskUsage,
  isImageName,
  joinPath,
  listFiles,
  previewUrl,
  uploadFiles,
  type FileEntry,
  type Listing,
  type Usage,
} from '@/api/files'
import type { ApiErrorResponse } from '@/api/client'
import { formatBytes } from '@/utils/string'
import { formatDate, formatRelativeTime } from '@/utils/time'
import ErrorMessage from '@/components/ErrorMessage.vue'
import LoaderBlock from '@/components/LoaderBlock.vue'
import ImageViewer, { type ViewerImage } from '@/components/files/ImageViewer.vue'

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
const message = ref('')
const dragging = ref(false)
const fileInput = ref<HTMLInputElement>()
/** Names of the selected entries of the current directory */
const selected = ref(new Set<string>())
const deleting = ref(false)
/** Thumbnails download the full images, so they are off unless asked for */
const showThumbnails = ref(false)
/** Index in `images` of the image open in the viewer */
const viewerIndex = ref<number>()
/** Measured disk usage of the subdirectories of the current directory, by name */
const usages = ref(new Map<string, Usage>())
/** Disk usage of the current directory itself */
const total = ref<Usage>()
/** Running measurements by subdirectory name, '' for the whole current directory */
const measuring = ref(new Map<string, AbortController>())

/** The directory is kept in the URL, so that back/forward and reloads work */
const currentPath = computed(() => (typeof route.query.path === 'string' ? route.query.path : ''))

async function load() {
  // Sizes measured before are outdated after an upload, a deletion or a refresh
  stopMeasuring()
  loading.value = true
  try {
    listing.value = await listFiles(currentPath.value)
    error.value = undefined
    // Entries deleted or renamed meanwhile drop out of the selection
    const names = new Set(listing.value.entries.map((e) => e.name))
    selected.value = new Set([...selected.value].filter((name) => names.has(name)))
    pathInput.value = listing.value.path
  } catch (e) {
    error.value = e as ApiErrorResponse
    pathInput.value = currentPath.value
  } finally {
    loading.value = false
  }
}

watch(
  currentPath,
  () => {
    selected.value = new Set()
    viewerIndex.value = undefined
    load()
  },
  { immediate: true },
)

function open(path: string) {
  message.value = ''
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

function stopMeasuring() {
  for (const controller of measuring.value.values()) controller.abort()
  measuring.value = new Map()
  usages.value = new Map()
  total.value = undefined
}

/** Measures a subdirectory, or with no name the current directory and all its subdirectories */
async function measure(name = '') {
  const dir = listing.value?.path
  if (!dir || measuring.value.has(name)) return
  const controller = new AbortController()
  measuring.value.set(name, controller)
  try {
    const report = await getDiskUsage(name ? joinPath(dir, name) : dir, controller.signal)
    if (name) {
      usages.value.set(name, report)
    } else {
      total.value = report
      for (const [child, usage] of Object.entries(report.children)) usages.value.set(child, usage)
    }
  } catch (e) {
    if (!controller.signal.aborted) error.value = e as ApiErrorResponse
  } finally {
    // A newer measurement of the same entry may have replaced this one
    if (measuring.value.get(name) === controller) measuring.value.delete(name)
  }
}

function isMeasuring(name: string): boolean {
  return measuring.value.has(name) || measuring.value.has('')
}

/** "≥" when parts couldn't be read: the size is a lower bound */
function usageLabel(u: Usage): string {
  return (u.skipped ? '≥ ' : '') + formatBytes(u.size)
}

function usageTitle(u: Usage): string {
  const lines = [
    `Disk usage ${formatBytes(u.size)}, like du -x`,
    `Apparent size ${formatBytes(u.apparentSize)}`,
    `${u.files} files, ${u.dirs} folders`,
  ]
  if (u.skipped) lines.push(`${u.skipped} unreadable, not counted: the size is at least this`)
  if (u.mounts) lines.push(`${u.mounts} mounted filesystems inside, not counted`)
  return lines.join('\n')
}

/** Size used for sorting: measured usage for directories, -1 until measured */
function sizeOf(e: FileEntry): number {
  return isDir(e) ? (usages.value.get(e.name)?.size ?? -1) : e.size
}

function isDir(e: FileEntry): boolean {
  return e.type === 'dir' || (e.type === 'symlink' && e.targetType === 'dir')
}

function isImage(e: FileEntry): boolean {
  const type = e.type === 'symlink' ? e.targetType : e.type
  return type === 'file' && isImageName(e.name)
}

/** Images of the directory as shown, the viewer steps through them in this order */
const images = computed<ViewerImage[]>(() => {
  const dir = listing.value?.path ?? ''
  return entries.value.filter(isImage).map((e) => ({
    name: e.name,
    size: e.size,
    previewUrl: previewUrl(joinPath(dir, e.name)),
    downloadUrl: downloadUrl(joinPath(dir, e.name)),
  }))
})

function openImage(e: FileEntry) {
  viewerIndex.value = images.value.findIndex((image) => image.name === e.name)
}

function hideBroken(event: Event) {
  ;(event.target as HTMLImageElement).style.visibility = 'hidden'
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
    if (sortKey.value === 'size') order = sizeOf(a) - sizeOf(b)
    else if (sortKey.value === 'modified') order = Date.parse(a.modified) - Date.parse(b.modified)
    return (
      order * direction || a.name.localeCompare(b.name) * (sortKey.value === 'name' ? direction : 1)
    )
  })
})

/** Selected entries that are shown: hiding dotfiles also keeps them out of a deletion */
const selectedEntries = computed(() => entries.value.filter((e) => selected.value.has(e.name)))
const allSelected = computed(
  () => entries.value.length > 0 && selectedEntries.value.length === entries.value.length,
)

function toggle(name: string) {
  const next = new Set(selected.value)
  if (!next.delete(name)) next.add(name)
  selected.value = next
}

function toggleAll() {
  selected.value = allSelected.value ? new Set() : new Set(entries.value.map((e) => e.name))
}

async function deleteSelected() {
  const dir = listing.value?.path
  const targets = selectedEntries.value
  if (!dir || targets.length === 0) return

  const shown = 10
  const names = targets.slice(0, shown).map((e) => (e.type === 'dir' ? `${e.name}/` : e.name))
  if (targets.length > shown) names.push(`and ${targets.length - shown} more`)
  const notes = []
  if (targets.some((e) => e.type === 'dir'))
    notes.push('Folders are deleted with everything inside.')
  if (targets.some((e) => e.type === 'symlink'))
    notes.push('Links are deleted, not what they point to.')
  const question =
    `Delete ${targets.length} item${targets.length === 1 ? '' : 's'} from ${dir}?\n\n` +
    `${names.join('\n')}\n\n${notes.join(' ')} This can't be undone.`
  if (!confirm(question)) return

  deleting.value = true
  message.value = ''
  try {
    await deleteFiles(targets.map((e) => joinPath(dir, e.name)))
    message.value = `Deleted ${targets.length} item${targets.length === 1 ? '' : 's'}`
  } catch (e) {
    error.value = e as ApiErrorResponse
  } finally {
    deleting.value = false
    // Some items may have been deleted before a failure
    load()
  }
}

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
  message.value = ''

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
    message.value = `Uploaded ${result.saved.length} file${result.saved.length === 1 ? '' : 's'}`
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
    message.value = "Folders can't be uploaded, only files"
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
      <form class="path" @submit.prevent="openInput">
        <PhFolderOpen weight="duotone" :size="17" /><input
          v-model="pathInput"
          type="text"
          spellcheck="false"
          aria-label="Path"
        />
      </form>
      <button class="secondary up" :disabled="!listing?.parent" @click="open(listing!.parent!)">
        Up
      </button>
      <button class="secondary refresh" aria-label="Refresh" :disabled="loading" @click="load">
        <PhArrowsClockwise weight="duotone" :size="15" /><span v-if="!mobile">Refresh</span>
      </button>
      <button
        class="secondary disk"
        :disabled="!listing || measuring.has('')"
        title="Disk usage of every folder here, like du -x -d 1"
        @click="measure()"
      >
        Disk usage
      </button>
      <button class="send" :disabled="!listing || !!upload" @click="fileInput?.click()">
        <PhUploadSimple weight="duotone" :size="16" />Upload
      </button>
      <button
        v-if="selectedEntries.length"
        class="danger"
        :disabled="deleting"
        @click="deleteSelected"
      >
        Delete ({{ selectedEntries.length }})
      </button>
      <input ref="fileInput" type="file" multiple hidden @change="onFilesPicked" />
    </div>

    <nav v-if="listing" class="crumbs">
      <template v-for="(crumb, i) in mobile ? [] : crumbs" :key="crumb.path">
        <span v-if="i > 1" class="muted">/</span>
        <a href="#" @click.prevent="open(crumb.path)">{{ crumb.name }}</a>
      </template>
      <span v-if="total" class="muted total hint" :title="usageTitle(total)">
        · Total {{ usageLabel(total) }}
      </span>
      <span v-else-if="measuring.has('')" class="muted total">
        · Calculating sizes...
        <a href="#" @click.prevent="measuring.get('')?.abort()">Cancel</a>
      </span>
      <label class="hidden-toggle" title="Small previews of images. They download the full images">
        <input v-model="showThumbnails" type="checkbox" />
        Image previews
      </label>
      <label>
        <input v-model="showHidden" type="checkbox" />
        Show hidden
        <span v-if="hiddenCount && !showHidden" class="muted">({{ hiddenCount }})</span>
      </label>
      <span class="muted count"
        >{{ entries.length }} items · {{ selectedEntries.length }} selected</span
      >
    </nav>

    <ErrorMessage :error="error" @dismiss="error = undefined" />

    <div v-if="upload" class="upload">
      <span>Uploading {{ upload.count }} file{{ upload.count === 1 ? '' : 's' }}...</span>
      <div class="bar"><div :style="{ width: `${upload.progress * 100}%` }"></div></div>
      <span class="mono">{{ Math.round(upload.progress * 100) }}%</span>
      <button class="secondary" @click="upload.controller.abort()">Cancel</button>
    </div>
    <div v-else-if="message" class="muted">{{ message }}</div>

    <div
      v-if="listing"
      :class="['drop-zone', { dragging }]"
      @dragover.prevent="dragging = !upload"
      @dragleave.self="dragging = false"
      @drop.prevent="onDrop"
    >
      <table class="data-table compact">
        <thead>
          <tr>
            <th class="check">
              <input
                type="checkbox"
                aria-label="Select all"
                :checked="allSelected"
                :indeterminate="selectedEntries.length > 0 && !allSelected"
                :disabled="entries.length === 0"
                @change="toggleAll"
              />
            </th>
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
            <th class="num">Actions</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="e in entries" :key="e.name" :class="{ selected: selected.has(e.name) }">
            <td class="check">
              <input
                type="checkbox"
                :aria-label="`Select ${e.name}`"
                :checked="selected.has(e.name)"
                @change="toggle(e.name)"
              />
            </td>
            <td class="name">
              <component
                v-if="!isImage(e) || !showThumbnails"
                :is="
                  isDir(e)
                    ? PhFolder
                    : isImage(e)
                      ? PhFileImage
                      : /\.(js|ts|json|yaml|html|sh|py|go|vue|css)$|^Dockerfile$/i.test(e.name)
                        ? PhFileCode
                        : /\.(md|txt|log)$/i.test(e.name)
                          ? PhFileText
                          : PhFile
                "
                weight="duotone"
                :size="17"
                :class="{ folder: isDir(e) }"
              />
              <a
                v-if="isDir(e)"
                href="#"
                class="dir"
                @click.prevent="open(joinPath(listing.path, e.name))"
                >{{ e.name }}/</a
              >
              <a v-else-if="isImage(e)" href="#" class="image" @click.prevent="openImage(e)">
                <img
                  v-if="showThumbnails"
                  class="thumb"
                  loading="lazy"
                  alt=""
                  :src="previewUrl(joinPath(listing.path, e.name))"
                  @error="hideBroken"
                />{{ e.name }}</a
              >
              <span v-else :class="{ muted: e.type === 'other' }">{{ e.name }}</span>
              <span v-if="e.type === 'symlink'" class="muted">
                → {{ e.target }}
                <span v-if="!e.targetType" class="broken">(broken)</span>
              </span>
            </td>
            <td class="num mono size">
              <template v-if="e.type === 'dir'">
                <span
                  v-if="usages.get(e.name)"
                  class="hint"
                  :title="usageTitle(usages.get(e.name)!)"
                >
                  {{ usageLabel(usages.get(e.name)!) }}
                </span>
                <span v-else-if="isMeasuring(e.name)" class="muted">...</span>
                <a
                  v-else
                  href="#"
                  class="calculate"
                  title="Disk usage of this folder, like du -x"
                  @click.prevent="measure(e.name)"
                  >Calculate</a
                >
              </template>
              <template v-else-if="!isDir(e)">{{ formatBytes(e.size) }}</template>
            </td>
            <td class="mono" :title="e.mode">{{ e.permissions }}</td>
            <td class="mono">
              {{ e.user }}<span class="muted">:{{ e.group }}</span>
            </td>
            <td class="muted nowrap" :title="formatRelativeTime(e.modified)">
              {{ formatDate(e.modified) }}
            </td>
            <td class="menu">
              <RowActions
                inline
                :label="e.name"
                :properties="[
                  ['Path', listing.path],
                  ['Size', formatBytes(e.size)],
                  ['Permissions', e.permissions],
                  ['Owner', e.user + ':' + e.group],
                  ['Modified', formatDate(e.modified)],
                ]"
              >
                <a
                  v-if="canDownload(e)"
                  class="download"
                  :href="downloadUrl(joinPath(listing.path, e.name))"
                  :title="isDir(e) ? 'Download as .tar.gz, may be large' : 'Download'"
                  download
                  >{{ isDir(e) ? 'Download .tar.gz' : 'Download' }}</a
                >
              </RowActions>
            </td>
          </tr>
          <tr v-if="entries.length === 0">
            <td colspan="7" class="muted">
              {{ hiddenCount ? 'Only hidden files here' : 'Empty directory' }}
            </td>
          </tr>
        </tbody>
      </table>
      <div class="drop-hint muted">Drop files here to upload them to {{ listing.path }}</div>
    </div>
    <LoaderBlock v-else-if="loading" />

    <ImageViewer
      v-if="viewerIndex !== undefined && viewerIndex >= 0"
      v-model="viewerIndex"
      :images="images"
      @close="viewerIndex = undefined"
    />
  </div>
</template>

<style scoped>
.files {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.toolbar {
  gap: 8px;
  margin: 0;
}
.path {
  flex: 1;
  position: relative;
  min-width: 160px;
}
.path svg {
  position: absolute;
  top: 5px;
  left: 9px;
  color: var(--accent-text-color);
}
.path input[type='text'] {
  width: 100%;
  font-family: var(--monospace-font);
  padding-left: 34px;
}
.crumbs {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  min-height: 20px;
}
.count {
  margin-left: auto;
}
.name svg {
  vertical-align: middle;
  margin-right: 8px;
  color: var(--secondary-text-color);
}
.name .folder {
  color: var(--accent-text-color);
}
.name a {
  color: inherit;
  font-weight: 500;
}
.check {
  padding-right: 0;
}
td {
  height: 34px;
}
.thumb {
  width: 32px;
  height: 32px;
  margin-right: 8px;
  vertical-align: middle;
  object-fit: cover;
  border-radius: var(--border-radius);
  background-color: var(--lighter-bg-color);
}

.hidden-toggle {
  margin-left: 12px;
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
  outline: 2px dashed transparent;
  border-radius: var(--border-radius);
}

.drop-zone.dragging {
  outline-color: var(--primary-color);
}

.drop-hint {
  display: none;
  padding: 8px;
  text-align: center;
}

.drop-zone.dragging .drop-hint {
  display: block;
}

.check {
  width: 1%;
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

.broken {
  color: var(--danger-color);
}

.num {
  text-align: right;
}

.nowrap,
.size {
  white-space: nowrap;
}

/* Sizes with details in their tooltip */
.hint {
  cursor: help;
}

.calculate {
  font-family: 'Inter Variable', sans-serif;
  color: var(--secondary-text-color);
}

.total {
  margin-left: 8px;
}

.muted {
  color: var(--secondary-text-color);
}
@media (max-width: 700px) {
  .files {
    gap: 8px;
    position: relative;
  }
  .toolbar {
    display: contents;
  }
  .up {
    position: absolute;
    right: 0;
    top: 0;
    width: 46px;
  }
  .path {
    margin-right: 54px;
  }
  .path svg {
    top: 11px;
  }
  .toolbar .refresh,
  .send {
    top: -50px;
    right: 0;
    position: absolute;
  }
  .send {
    right: 48px;
  }
  .disk.secondary {
    position: absolute;
    right: 0;
    top: 46px;
    padding: 0;
    background: none;
    color: var(--accent-text-color);
    border: none;
    font-size: 12px;
  }
  .crumbs {
    padding-right: 76px;
    min-height: 36px;
    gap: 4px 10px;
  }
  .hidden-toggle {
    margin: 0;
    order: 1;
  }
  .count {
    display: none;
  }
  table {
    --columns: 32px minmax(0, 1fr) 80px 42px;
    --row-height: 54px;
  }
  tr > :is(:nth-child(4), :nth-child(5), th:nth-child(6), th:last-child) {
    display: none;
  }
  tr td.check,
  tr td.size {
    grid-row: 1/3;
  }
  tr td.size {
    grid-column: 3;
    white-space: normal;
  }
  tr td.nowrap {
    grid-column: 2;
    grid-row: 2;
    font-size: 11px;
    white-space: normal;
    padding-left: 25px;
  }
  tr td.name {
    font-weight: 500;
    font-size: 13px;
  }
  tr td.check {
    width: auto;
  }
  .thumb {
    width: 20px;
    height: 20px;
  }
  .upload {
    flex-wrap: wrap;
  }

  .up {
    padding: 0;
  }
  .toolbar .refresh {
    padding: 0;
  }
  tr td.size {
    padding-right: 7px;
  }
  .name svg {
    width: 20px;
    height: 20px;
  }
}
</style>
