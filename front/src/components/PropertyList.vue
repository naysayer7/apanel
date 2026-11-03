<script setup lang="ts">
export type Property = [label: string, value: string | number | boolean | null | undefined | string[]]

defineProps<{
  items: Property[]
}>()

function format(value: Property[1]): string {
  if (Array.isArray(value)) return value.length ? value.join('\n') : '-'
  if (value === null || value === undefined || value === '') return '-'
  if (typeof value === 'boolean') return value ? 'Yes' : 'No'
  return String(value)
}
</script>

<template>
  <dl class="property-list">
    <template v-for="[label, value] in items" :key="label">
      <dt>{{ label }}</dt>
      <dd>{{ format(value) }}</dd>
    </template>
  </dl>
</template>

<style scoped>
.property-list {
  display: grid;
  grid-template-columns: max-content 1fr;
  gap: 6px 24px;
  margin: 0;
}

dt {
  color: var(--secondary-text-color);
}

dd {
  margin: 0;
  white-space: pre-wrap;
  word-break: break-all;
  font-family: var(--monospace-font);
}
</style>
