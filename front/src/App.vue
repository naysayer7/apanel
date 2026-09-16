<script setup lang="ts">
import { useRoute } from 'vue-router'
import SidePanel from './components/side-panel/SidePanel.vue'
import { Layout } from './router/index.ts'

const route = useRoute()
</script>

<template>
  <main>
    <template v-if="route.meta.layout === Layout.Blank">
      <RouterView class="view" />
    </template>
    <template v-else>
      <SidePanel />
      <RouterView class="view" />
    </template>
    <ToastList />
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
