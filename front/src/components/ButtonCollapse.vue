<script setup lang="ts">
defineProps<{
  collapsed: boolean
  disabled?: boolean
}>()
</script>

<template>
  <button
    :disabled="disabled"
    :aria-expanded="!collapsed"
    :aria-label="collapsed ? 'Expand' : 'Collapse'"
  >
    <svg width="16" height="16" viewBox="0 0 16 16" aria-hidden="true">
      <path d="M6 4l4 4-4 4" :opacity="collapsed ? 1 : 0" />
      <path d="M4 6l4 4 4-4" :opacity="collapsed ? 0 : 1" />
    </svg>
  </button>
</template>

<style scoped>
button {
  background: none;
  color: var(--secondary-text-color);
  border: none;
  cursor: pointer;
  padding: 2px;
}

button:hover:not(:disabled) {
  background-color: var(--hover-bg-color);
}

button:disabled {
  cursor: not-allowed;
  opacity: 0.5;
}

path {
  fill: none;
  stroke: currentColor;
  stroke-width: 1.7;
  stroke-linecap: round;
  stroke-linejoin: round;
  transition: opacity var(--transition-duration) ease-in-out;
}
</style>
