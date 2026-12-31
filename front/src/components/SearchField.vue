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
  top: 50%;
  transform: translateY(-50%);
  color: var(--secondary-text-color);
  pointer-events: none;
}
label input[type='search'] {
  width: 100%;
  padding-left: 28px;
}
@media (max-width: 700px) {
  label {
    min-width: 0;
  }
  svg {
    width: 18px;
    height: 18px;
    left: 10px;
  }
  label input[type='search'] {
    padding-left: 34px;
  }
}
</style>
