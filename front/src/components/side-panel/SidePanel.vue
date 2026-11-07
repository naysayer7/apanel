<script lang="ts" setup>
import { useRoute } from 'vue-router'

const route = useRoute()

const items = [
  { name: 'Processes', path: '/processes' },
  { name: 'Files', path: '/files' },
  { name: 'Network', path: '/network' },
  { name: 'Sensors', path: '/sensors' },
  { name: 'Services', path: '/systemd' },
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
        :aria-current="isActive(item.path) ? 'page' : undefined"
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
  flex-shrink: 0;
  position: sticky;
  left: 0;
  top: 0;

  height: 100vh;

  border-right: var(--border);
  overflow-y: auto;
}

.logo {
  height: 56px;
  padding: 0 20px;

  display: flex;
  align-items: center;

  font-size: 22px;
  font-weight: bold;
  letter-spacing: 0.02em;

  border-bottom: var(--border);
}

nav {
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding: 8px;
}

.item {
  display: block;
  padding: 8px 12px;
  border-radius: var(--border-radius);

  color: var(--text-color);
  text-decoration: none;

  transition: background-color calc(var(--transition-duration) / 2) ease;
}

.item:hover {
  background-color: var(--hover-bg-color);
}

.item.active {
  /* A tint of the accent works on both themes' backgrounds */
  background-color: color-mix(in srgb, var(--primary-color) 18%, transparent);
  color: var(--accent-text-color);
  font-weight: 600;
}
</style>
