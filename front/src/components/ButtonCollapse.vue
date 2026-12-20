<script setup lang="ts">
import { PhCaretDown } from '@phosphor-icons/vue'
defineProps<{
  collapsed: boolean
  disabled?: boolean
}>()

const emit = defineEmits<{
  (e: 'click', clickEvent: MouseEvent): void
}>()
</script>

<template>
  <button
    :disabled="disabled"
    :aria-expanded="!collapsed"
    :aria-label="collapsed ? 'Expand' : 'Collapse'"
    @click="emit('click', $event)"
    :class="{
      collapsed,
    }"
  >
    <PhCaretDown weight="bold" :size="13" />
  </button>
</template>

<style scoped>
button {
  background: none;
  color: inherit;
  border: none;
  cursor: pointer;
  padding: 2px;

  will-change: transform;
  transition: transform var(--transition-duration) ease-in-out;
}

button:hover:not(:disabled) {
  background-color: var(--hover-bg-color);
}

button:disabled {
  cursor: not-allowed;
  opacity: 0.5;
}

button.collapsed {
  transform: rotate(-90deg);
}
</style>
