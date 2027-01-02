<script setup lang="ts">
export type Property = [
  label: string,
  value: string | number | boolean | null | undefined | string[],
  link?: string,
]

defineProps<{
  items: Property[]
  title?: string
  linkLabel?: boolean
}>()

function format(value: Property[1]): string {
  if (Array.isArray(value)) return value.length ? value.join('\n') : '-'
  if (value === null || value === undefined || value === '') return '-'
  if (typeof value === 'boolean') return value ? 'Yes' : 'No'
  return String(value)
}
</script>

<template>
  <div v-if="items.length" :class="{ card: title }">
    <h4 v-if="title">{{ title }}</h4>
    <dl class="property-list">
      <div v-for="[label, value, link] in items" :key="label">
        <dt>
          <RouterLink v-if="linkLabel && link" :to="link">{{ label }}</RouterLink
          ><template v-else>{{ label }}</template>
        </dt>
        <dd>
          <RouterLink v-if="link && !linkLabel" :to="link">{{ format(value) }}</RouterLink
          ><template v-else>{{ format(value) }}</template>
        </dd>
      </div>
    </dl>
  </div>
</template>

<style scoped>
.property-list {
  display: grid;
  grid-template-columns: fit-content(48%) minmax(0, 1fr);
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

.property-list > div {
  display: contents;
}
.card {
  min-width: 0;
  background: var(--bg-color);
  border: var(--border);
  border-radius: var(--border-radius);
  overflow-wrap: anywhere;
}
.card h4 {
  border-bottom: var(--border);
  padding: 8px 12px;
}
.card dl {
  padding: 10px 12px;
  gap: 10px 20px;
  grid-template-columns: fit-content(48%) minmax(0, 1fr);
}
.card dt {
  min-width: min(100px, 25vw);
}
.card dd {
  word-break: normal;
}
@media (max-width: 700px) {
  .card dl {
    display: block;
    padding-block: 0;
  }
  .card dl > div {
    display: flex;
    justify-content: space-between;
    gap: 4px 14px;
    flex-wrap: wrap;
    padding: 10px 0;
  }
  .card dl > div + div {
    border-top: var(--border);
  }
  .card dt {
    min-width: 0;
  }
  .card dd {
    min-width: 0;
  }
}
</style>
