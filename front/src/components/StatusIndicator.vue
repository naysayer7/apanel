<script setup lang="ts">
defineProps<{
  state: 'running' | 'exited' | 'paused' | 'restarting' | 'dead'
}>()
</script>

<template>
  <span :class="state"></span>
</template>

<style scoped>
span {
  --size: 12px;

  display: block;
  width: var(--size);
  min-width: var(--size);
  height: var(--size);
  min-height: var(--size);
  border-radius: 50%;
  border: var(--border);

  background-color: var(--danger-color);

  transition: background-color var(--transition-duration) ease-in-out;
}

.running {
  background-color: var(--success-color);
}

.exited {
  background-color: var(--danger-color);
}

.paused {
  background-color: var(--warning-color);
}

.restarting {
  background-color: var(--warning-color);
}

.dead {
  background-color: var(--danger-color);
}
</style>
