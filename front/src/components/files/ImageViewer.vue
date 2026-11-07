<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { formatBytes } from '@/utils/string'

export interface ViewerImage {
  name: string
  size: number
  previewUrl: string
  downloadUrl: string
}

const props = defineProps<{
  images: ViewerImage[]
}>()

/** Index of the shown image */
const index = defineModel<number>({ required: true })

const emit = defineEmits<{
  (e: 'close'): void
}>()

const image = computed(() => props.images[index.value])
const dimensions = ref('')
const failed = ref(false)

watch(index, () => {
  dimensions.value = ''
  failed.value = false
})

function step(delta: number) {
  const count = props.images.length
  if (count > 1) index.value = (index.value + delta + count) % count
}

function onLoad(event: Event) {
  const img = event.target as HTMLImageElement
  dimensions.value = `${img.naturalWidth} × ${img.naturalHeight}`
}

function onKey(event: KeyboardEvent) {
  if (event.key === 'Escape') emit('close')
  else if (event.key === 'ArrowLeft') step(-1)
  else if (event.key === 'ArrowRight') step(1)
}

onMounted(() => window.addEventListener('keydown', onKey))
onUnmounted(() => window.removeEventListener('keydown', onKey))
</script>

<template>
  <div v-if="image" class="viewer" role="dialog" aria-modal="true" @click.self="emit('close')">
    <div class="bar">
      <span class="name" :title="image.name">{{ image.name }}</span>
      <span class="muted">
        {{ [formatBytes(image.size), dimensions].filter(Boolean).join(' · ') }}
        <template v-if="images.length > 1"> · {{ index + 1 }} / {{ images.length }}</template>
      </span>
      <a :href="image.downloadUrl" download>Download</a>
      <button class="secondary" title="Close (Esc)" @click="emit('close')">Close</button>
    </div>

    <div class="stage" @click.self="emit('close')">
      <button
        v-if="images.length > 1"
        class="secondary nav"
        title="Previous (←)"
        aria-label="Previous image"
        @click="step(-1)"
      >
        ‹
      </button>
      <img
        v-if="!failed"
        :key="image.previewUrl"
        :src="image.previewUrl"
        :alt="image.name"
        @load="onLoad"
        @error="failed = true"
      />
      <div v-else class="failed">This image can't be shown: it may be damaged or unreadable</div>
      <button
        v-if="images.length > 1"
        class="secondary nav"
        title="Next (→)"
        aria-label="Next image"
        @click="step(1)"
      >
        ›
      </button>
    </div>
  </div>
</template>

<style scoped>
.viewer {
  position: fixed;
  inset: 0;
  z-index: 100;
  display: flex;
  flex-direction: column;
  background-color: rgb(0 0 0 / 85%);
}

.bar {
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 8px 16px;
  background-color: var(--lighter-bg-color);
  border-bottom: var(--border);
}

.name {
  font-weight: bold;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.bar a {
  margin-left: auto;
}

.stage {
  flex: 1;
  min-height: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 16px;
  padding: 16px;
}

img {
  max-width: 100%;
  max-height: 100%;
  object-fit: contain;
  /* Transparent images stay visible on the dark background */
  background: repeating-conic-gradient(#3a3a3a 0% 25%, #2a2a2a 0% 50%) 50% / 16px 16px;
}

.nav {
  flex-shrink: 0;
  font-size: 2em;
  line-height: 1;
  padding: 0.1em 0.4em;
}

.failed {
  color: var(--secondary-text-color);
}

.muted {
  color: var(--secondary-text-color);
}
</style>
