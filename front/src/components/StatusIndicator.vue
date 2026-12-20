<script setup lang="ts">
defineProps<{
  state: 'green' | 'red' | 'yellow' | 'blue' | 'gray'
  tooltip?: string
}>()
</script>

<template>
  <span :class="state" :title="tooltip"></span>
</template>

<style scoped>
span {
  --size: 6px;

  display: inline-block;
  vertical-align: middle;
  margin-right: 7px;
  width: var(--size);
  min-width: var(--size);
  height: var(--size);
  min-height: var(--size);
  border-radius: 50%;

  background-color: var(--danger-color);

  transition: background-color var(--transition-duration) ease-in-out;
}

.green {
  background-color: var(--success-color);
}

.red {
  background-color: var(--danger-color);
}

.yellow {
  background-color: var(--warning-color);
}

.blue {
  background-color: var(--info-color);
}

.gray {
  background-color: var(--secondary-color);
}
</style>
