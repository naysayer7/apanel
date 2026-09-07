<script setup lang="ts">
const { value } = defineProps<{
  value: number
}>()
</script>

<template>
  <div class="progress-bar-wrapper">
    <div class="right">
      <slot name="left"></slot>
    </div>
    <div class="progress-bar">
      <div class="progress" :style="{ width: value + '%' }"></div>
    </div>
    <div class="right">
      <slot name="right"></slot>
    </div>
  </div>
</template>

<style scoped>
.progress-bar-wrapper {
  --height: 24px;

  position: relative;

  display: flex;
  align-items: center;
  gap: 5px;
  padding: 4px;

  width: 100%;
  height: var(--height);

  background-color: var(--bg-color);
}

.progress-bar-wrapper > * {
  z-index: 3;
}

.progress-bar-wrapper::before {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  z-index: 1;
  border: var(--border);
  border-width: 2px;
}

.progress-bar-wrapper::after {
  content: '';
  position: absolute;
  top: 0;
  left: 50%;
  transform: translateX(-50%);
  width: calc(100% - var(--height));
  height: 100%;
  z-index: 2;
  background-color: var(--bg-color);
}

.progress-bar {
  width: 100%;
  height: 100%;

  background-color: var(--lighter-bg-color);
}

.progress {
  height: 100%;

  background-color: currentColor;
}

.right,
.left {
  color: var(--text-color);

  line-height: 100%;
  font-size: 12px;
}
</style>
