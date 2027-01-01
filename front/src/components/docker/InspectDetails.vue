<script setup lang="ts">
import type { DockerInspect } from '@/api/docker/docker'
import type { Type } from '@/api/docker/events'
import { useDockerResource } from '@/utils/docker'
import ErrorMessage from '../ErrorMessage.vue'
import LoaderBlock from '../LoaderBlock.vue'

const props = defineProps<{
  title: string
  /** Where the back link leads */
  back: string
  fetch: () => Promise<DockerInspect>
  /** Event types after which the data is fetched again */
  eventTypes: Type[]
  hideRaw?: boolean
}>()

defineSlots<{
  default(props: { data: DockerInspect }): unknown
  actions(props: { data: DockerInspect }): unknown
}>()

const { data, error } = useDockerResource(props.fetch, props.eventTypes)
</script>

<template>
  <div class="inspect-details">
    <div class="header">
      <RouterLink :to="back">&larr; Back</RouterLink>
      <h3>{{ title }}</h3>
      <div class="actions">
        <slot v-if="data" name="actions" :data="data" />
      </div>
    </div>

    <ErrorMessage :error="error" @dismiss="error = undefined" />

    <template v-if="data">
      <slot :data="data" />
      <details v-if="!hideRaw" class="raw">
        <summary>Inspect (raw JSON)</summary>
        <pre>{{ JSON.stringify(data, null, 2) }}</pre>
      </details>
    </template>
    <LoaderBlock v-else-if="!error" />
  </div>
</template>

<style scoped>
.header {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 16px;
  margin-bottom: 16px;
}

h3 {
  margin: 0;
  word-break: break-all;
}

.actions {
  margin-left: auto;
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}

@media (max-width: 700px) {
  .actions:not(:empty) {
    width: 100%;
  }
  .actions :deep(button) {
    flex: 1;
    padding-inline: 8px;
  }
}

.inspect-details :deep(section) {
  margin-bottom: 24px;
}

.inspect-details :deep(h4) {
  margin: 0 0 8px;
  padding-bottom: 4px;
  border-bottom: var(--border);
}

.raw summary {
  cursor: pointer;
  font-weight: bold;
}

.raw pre {
  background-color: var(--lighter-bg-color);
  border: var(--border);
  border-radius: var(--border-radius);
  padding: 12px;
  overflow-x: auto;
  font-family: var(--monospace-font);
}
</style>
