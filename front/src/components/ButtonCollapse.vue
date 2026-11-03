<script setup lang="ts">
defineProps<{
  collapsed: boolean,
  disabled?: boolean,
}>()

const emit = defineEmits<{
  (e: 'click', clickEvent: MouseEvent): void
}>()
</script>

<template>
  <button :disabled="disabled" @click="emit('click', $event)" :class="{
    collapsed,
  }">^</button>
</template>

<style scoped>
button {
  background: none;
  border: none;
  cursor: pointer;
  padding: 8px;

  will-change: transform;
  transition: transform var(--transition-duration) ease-in-out;
}

button:disabled {
  cursor: not-allowed;
  opacity: 0.5;
}

button.collapsed {
  transform: rotate(180deg);
}
</style>
