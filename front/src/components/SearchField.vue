<script setup lang="ts">
import { PhMagnifyingGlass } from '@phosphor-icons/vue'
defineProps<{ placeholder: string }>()
const query = defineModel<string>()
</script>
<template>
  <label
    ><PhMagnifyingGlass :size="16" weight="duotone" /><input
      v-model="query"
      type="search"
      :placeholder="placeholder"
      :aria-label="placeholder"
  /></label>
</template>
<style scoped>
label {
  position: relative;
  display: inline-flex;
}
svg {
  position: absolute;
  left: 8px;
  top: 6px;
  color: var(--secondary-text-color);
  pointer-events: none;
}
label input[type='search'] {
  width: 100%;
  padding-left: 28px;
}
</style>
