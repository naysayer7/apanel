<script setup lang="ts">
defineProps<{ value: number; vertical?: boolean }>()
</script>
<template>
  <div class="track" :class="{ vertical }" aria-hidden="true">
    <div :style="{ [vertical ? 'height' : 'width']: Math.min(100, Math.max(0, value)) + '%' }" />
  </div>
</template>
<style scoped>
.track {
  background: var(--border-color);
  height: 6px;
  border-radius: 1px;
  overflow: hidden;
}
.track div {
  height: 100%;
  background: currentColor;
}
.vertical {
  display: flex;
  align-items: end;
}
.vertical div {
  width: 100%;
}
</style>
