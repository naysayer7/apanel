<script setup lang="ts">
const logs = defineModel<boolean>({ required: true })
</script>
<template>
  <nav class="tab-strip" :style="{ '--active': Number(logs) }">
    <button :aria-pressed="!logs" @click="logs = false">Details</button>
    <button :aria-pressed="logs" @click="logs = true">Logs</button>
  </nav>
</template>
<style scoped>
.tab-strip {
  grid-template-columns: repeat(2, 86px);
}
.tab-strip::after {
  width: 86px;
}
button {
  color: var(--secondary-text-color);
  background: transparent;
  border: none;
  height: 33px;
  font-size: 13px;
}
button:hover:enabled {
  background: var(--hover-bg-color);
}
button[aria-pressed='true'] {
  color: var(--accent-text-color);
  font-weight: 600;
}
@media (max-width: 700px) {
  .tab-strip {
    grid-template-columns: repeat(2, 1fr);
  }
  .tab-strip::after {
    width: 50%;
  }
  button {
    height: 43px;
  }
}
</style>
