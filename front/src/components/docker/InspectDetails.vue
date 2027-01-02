<script setup lang="ts">
import { computed, ref, watch, nextTick } from 'vue'
import { PhArrowLeft, PhCaretRight } from '@phosphor-icons/vue'
import type { DockerInspect } from '@/api/docker/docker'
import type { Type } from '@/api/docker/events'
import { useDockerResource, shortId } from '@/utils/docker'
import ErrorMessage from '../ErrorMessage.vue'
import LoaderBlock from '../LoaderBlock.vue'

const props = defineProps<{
  title: (data: DockerInspect) => string
  back: 'Containers' | 'Images' | 'Volumes' | 'Networks'
  fetch: () => Promise<DockerInspect>
  eventTypes: Type[]
  hideRaw?: boolean
}>()
defineSlots<{
  default(props: { data: DockerInspect }): unknown
  actions?(props: { data: DockerInspect }): unknown
  tabs?(): unknown
}>()
const { data, error } = useDockerResource(props.fetch, props.eventTypes)
const raw = ref(false)
const root = ref<HTMLElement>()
async function toggleRaw() {
  raw.value = !raw.value
  await nextTick()
  root.value?.scrollIntoView({ block: 'start' })
}
watch(
  () => props.hideRaw,
  () => (raw.value = false),
)
const json = computed(() =>
  JSON.stringify(data.value, null, 2)
    .split('\n')
    .map((line) => {
      const key = line.match(/^\s*"(?:[^"\\]|\\.)*":/)?.[0] ?? ''
      return { key, value: line.slice(key.length) }
    }),
)
</script>

<template>
  <div ref="root" class="inspect-details">
    <RouterLink class="back" :to="'/docker/' + back.toLowerCase()"
      ><PhArrowLeft :size="17" /> {{ back }}</RouterLink
    >
    <ErrorMessage :error="error" @dismiss="error = undefined" />
    <template v-if="data">
      <div class="heading">
        <h2>
          {{ title(data) }}
          <span v-if="data.Id && title(data) !== shortId(data.Id)" class="mono muted">{{
            shortId(data.Id)
          }}</span>
        </h2>
        <div v-if="$slots.actions" class="actions"><slot name="actions" :data="data" /></div>
      </div>
      <slot name="tabs" />
      <slot v-if="!raw" :data="data" />
      <section v-if="!hideRaw" class="raw">
        <button :aria-expanded="raw" @click="toggleRaw">
          <PhCaretRight :size="14" /> Inspect (raw JSON)
        </button>
        <pre
          v-if="raw"
          tabindex="0"
        ><span v-for="(line,index) in json" :key="index" class="line"><span class="key">{{line.key}}</span><span :class="{good:line.value.includes('&quot;')}">{{line.value}}</span>{{ '\n' }}</span></pre>
      </section>
    </template>
    <LoaderBlock v-else-if="!error" />
  </div>
</template>

<style scoped>
.inspect-details {
  display: flex;
  flex-direction: column;
  gap: 10px;
  overflow-wrap: anywhere;
  line-height: 18px;
}
.heading,
.back,
.actions {
  display: flex;
  align-items: center;
  gap: 8px;
}
.back {
  align-self: flex-start;
  height: 24px;
  margin: -4px 0 -6px;
}
.heading {
  justify-content: space-between;
  flex-wrap: wrap;
  min-height: 30px;
}
h2 {
  font-size: 20px;
  line-height: 26px;
}
h2 span {
  font-size: 12px;
  font-weight: 400;
  margin-left: 8px;
  vertical-align: middle;
}
.actions :deep(button) {
  min-width: 76px;
}
.actions :deep(.danger) {
  background: var(--bg-color);
  border: var(--control);
  color: var(--danger-color);
}
.actions :deep(.danger:hover:enabled) {
  background: var(--hover-bg-color);
}
.inspect-details :deep(.columns) {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
}
.inspect-details :deep(.stack) {
  display: flex;
  flex-direction: column;
  gap: 10px;
  min-width: 0;
}
.inspect-details :deep(.stack:empty),
.inspect-details :deep(.columns:empty) {
  display: none;
}
.inspect-details :deep(.overview),
.raw {
  margin: 0;
  border: var(--border);
  border-radius: var(--border-radius);
  background: var(--bg-color);
}
.inspect-details :deep(.overview) {
  display: flex;
  padding-block: 12px;
}
.inspect-details :deep(.overview > div) {
  flex: 1;
  min-width: 0;
  padding: 0 15px;
}
.inspect-details :deep(.overview > div + div) {
  border-left: var(--border);
}
.inspect-details :deep(.overview dt) {
  color: var(--secondary-text-color);
}
.inspect-details :deep(.overview dd) {
  margin: 4px 0 0;
  font: 15px/20px var(--monospace-font);
}
.inspect-details :deep(.overview dd.status) {
  font-family: inherit;
  font-weight: 500;
  text-transform: capitalize;
}
.inspect-details :deep(.columns > :only-child),
.inspect-details :deep(.columns > :first-child:has(+ .stack:empty)) {
  grid-column: 1/-1;
}

.inspect-details :deep(.overview dd a) {
  font-family: 'Inter Variable', sans-serif;
}
.raw button {
  background: transparent;
  color: inherit;
  width: 100%;
  height: 38px;
  justify-content: start;
  padding: 0 12px;
  font-size: 13px;
}
.raw button:hover {
  background: var(--hover-bg-color);
}
.raw svg {
  color: var(--secondary-text-color);
  transition: transform var(--transition-duration);
}
.raw [aria-expanded='true'] svg {
  transform: rotate(90deg);
}
pre {
  margin: 0;
  white-space: pre-wrap;
  overflow: auto;
  max-height: 65dvh;
  line-height: 20px;
  padding: 10px 12px;
  border-top: var(--border);
  counter-reset: line;
}
.line {
  display: block;
  position: relative;
  padding-left: 4ch;
}
.line::before {
  counter-increment: line;
  content: counter(line);
  position: absolute;
  left: 0;
  color: var(--secondary-text-color);
  user-select: none;
}
.key {
  color: var(--accent-text-color);
}
@media (max-width: 900px) {
  .inspect-details :deep(.columns) {
    grid-template-columns: minmax(0, 1fr);
  }
}
@media (max-width: 700px) {
  .back {
    height: 36px;
    font-size: 13px;
  }
  .heading {
    gap: 12px;
  }
  .actions {
    width: 100%;
  }
  .actions :deep(button) {
    flex: 1;
    padding-inline: 5px;
  }
  .inspect-details :deep(.overview > div) {
    padding-inline: clamp(7px, 3vw, 12px);
  }
  .inspect-details :deep(.overview dd) {
    font-size: 13px;
  }
  .raw button {
    height: 44px;
  }
}
</style>
