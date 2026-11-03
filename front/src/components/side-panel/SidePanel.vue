<script lang="ts" setup>
import { useRoute } from 'vue-router'

const route = useRoute()

const items = [
  { name: 'Processes', path: '/processes' },
  { name: 'Files', path: '/files' },
  { name: 'Network', path: '/network' },
  { name: 'Sensors', path: '/sensors' },
  { name: 'Cron', path: '/cron' },
  { name: 'Docker', path: '/docker' },
  { name: 'Settings', path: '/settings' },
]

function isActive(path: string) {
  return route.path.startsWith(path)
}
</script>

<template>
  <div class="panel">
    <div class="logo">apanel</div>
    <nav>
      <RouterLink
        v-for="item in items"
        :key="item.path"
        :to="item.path"
        :class="['item', { active: isActive(item.path) }]"
      >
        {{ item.name }}
      </RouterLink>
    </nav>
  </div>
</template>

<style scoped>
.panel {
  background-color: var(--lighter-bg-color);
  width: var(--panel-width);
  position: sticky;
  left: 0;
  top: 0;

  height: 100vh;

  border-right: var(--border);
  border-left: var(--border);
  overflow-y: auto;
}

.logo {
  width: 100%;
  height: 64px;

  font-size: 48px;

  display: flex;
  align-items: center;
  justify-content: center;

  border-bottom: var(--border);
}

nav {
  display: flex;
  flex-direction: column;
  width: 100%;
}

.item {
  display: block;
  padding: 16px;
}

.item.active {
  background-color: var(--bg-color);
}
</style>
