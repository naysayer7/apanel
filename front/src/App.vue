<script setup lang="ts">
import SidePanel from './components/side-panel/SidePanel.vue'
</script>

<template>
  <main>
    <SidePanel />
    <RouterView class="view" />
  </main>
</template>

<style scoped>
main {
  display: flex;
  width: 100%;
  height: 100%;
}

.view {
  flex: 1;

  padding: 16px;
}
</style>
