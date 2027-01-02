<script setup lang="ts">
import { PhArrowsClockwise, PhDownloadSimple } from '@phosphor-icons/vue'
import SearchField from './SearchField.vue'

defineProps<{
  title?: string
  state: string
  stopped?: boolean
  loading?: boolean
  size?: string
  download: string
  downloadLabel: string
}>()
defineEmits<{ reload: [] }>()
const lines = defineModel<number>('lines', { required: true })
const follow = defineModel<boolean>('follow', { required: true })
const filter = defineModel<string>('filter', { required: true })
</script>

<template>
  <div class="log-controls">
    <div class="controls">
      <h4 v-if="title">{{ title }}</h4>
      <div class="selectors">
        <select
          v-model.number="lines"
          aria-label="Lines"
          title="How many of the latest entries to show"
        >
          <option v-for="n in [100, 500, 1000, 5000]" :key="n" :value="n">Last {{ n }}</option>
        </select>
        <slot />
      </div>
      <div class="status">
        <span v-if="stopped" class="muted">Container stopped</span>
        <template v-else>
          <label><input v-model="follow" type="checkbox" /> Follow</label>
          <span v-if="state === 'live'" class="good dot">Live</span>
          <span v-else-if="state === 'reconnecting'" class="muted">Reconnecting…</span>
        </template>
        <span
          v-if="size"
          class="muted size"
          title="Current file on disk, including both streams. Excludes rotated files."
          >{{ size }} on disk</span
        >
      </div>
      <SearchField v-model="filter" class="search" placeholder="Filter lines…" />
      <button class="secondary reload" :disabled="loading" @click="$emit('reload')">
        <PhArrowsClockwise weight="duotone" :size="16" /> Reload
      </button>
      <a
        :href="download"
        download
        title="Download the full history for this selection, ignoring search and line count"
      >
        <PhDownloadSimple :size="16" /> {{ downloadLabel }}
      </a>
    </div>
  </div>
</template>

<style scoped>
.log-controls {
  container-type: inline-size;
}
.controls,
.selectors,
.status,
a,
label {
  display: flex;
  align-items: center;
  gap: 8px;
}
h4 {
  margin-right: 12px;
  font-size: 14px;
}
.selectors {
  display: grid;
  grid-template-columns: 112px 160px;
}
.selectors > select,
.selectors :slotted(select) {
  min-width: 0;
  width: 100%;
  padding-inline: 6px;
  font-weight: 500;
}
.status {
  flex: 1;
  gap: 16px;
  flex-wrap: wrap;
  margin-inline: 8px;
  row-gap: 2px;
}
label {
  white-space: nowrap;
  gap: 5px;
  cursor: pointer;
}
.size {
  margin-left: auto;
  font-size: 12px;
}
.search {
  flex: 1;
  max-width: 260px;
  min-width: 110px;
}
.reload {
  padding: 0 8px;
  gap: 6px;
  min-width: 80px;
}
.reload svg {
  color: var(--secondary-text-color);
}
a {
  height: 28px;
  justify-content: center;
  min-width: 146px;
  font-weight: 500;
  border: var(--control);
  border-radius: var(--border-radius);
  background: var(--bg-color);
}
a:hover {
  background: var(--hover-bg-color);
  text-decoration: none;
}
@container (max-width: 899px) {
  .controls {
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto auto;
    grid-template-areas: 'selectors status status' 'search reload download';
  }
  .selectors {
    grid-area: selectors;
    grid-template-columns: minmax(0, 2fr) minmax(0, 3fr);
  }
  .status {
    grid-area: status;
    margin: 0;
  }
  .search {
    grid-area: search;
    max-width: none;
    min-width: 0;
  }
  .reload {
    grid-area: reload;
  }
  a {
    grid-area: download;
  }
  h4 {
    display: none;
  }
}
@media (max-width: 700px) {
  .controls {
    font-size: 13px;
    grid-template-columns: minmax(0, 1fr) auto 92px;
    grid-template-areas: 'selectors selectors selectors' 'status status reload' 'search download download';
  }
  .status {
    gap: 4px 14px;
  }
  .size {
    margin-right: 6px;
  }
  .selectors :slotted(select),
  .selectors > select {
    padding-inline: 8px;
  }
  a {
    height: 40px;
    min-width: clamp(150px, 46vw, 179px);
    gap: 6px;
  }
}
@media (max-width: 370px) {
  .controls {
    grid-template-columns: minmax(0, 1fr) auto 80px;
    font-size: 12px;
  }
  .status {
    column-gap: 8px;
  }
  .size {
    font-size: 11px;
    margin: 0;
  }
  .reload {
    padding: 0 4px;
    gap: 3px;
  }
}
</style>
