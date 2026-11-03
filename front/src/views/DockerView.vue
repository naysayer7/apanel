<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { getDockerInfo, type DockerEngine } from '@/api/docker/docker'

const tabs = [
  { name: 'Containers', path: '/docker/containers' },
  { name: 'Images', path: '/docker/images' },
  { name: 'Volumes', path: '/docker/volumes' },
  { name: 'Networks', path: '/docker/networks' },
]

const engine = ref<DockerEngine>()
const engineError = ref<string>()

onMounted(async () => {
  try {
    engine.value = await getDockerInfo()
  } catch (e) {
    engineError.value = (e as { details?: string }).details || 'Failed to connect'
  }
})
</script>

<template>
  <div>
    <div class="header">
      <h2>{{ engine?.name === 'podman' ? 'Podman' : 'Docker' }}</h2>
      <span v-if="engine" class="engine" :title="engine.host">
        v{{ engine.version }} · API {{ engine.apiVersion }}
      </span>
      <span v-else-if="engineError" class="engine error" :title="engineError">Not connected</span>
    </div>
    <nav class="tabs">
      <RouterLink
        v-for="tab in tabs"
        :key="tab.path"
        :to="tab.path"
        :class="['tab', { active: $route.path.startsWith(tab.path) }]"
      >
        {{ tab.name }}
      </RouterLink>
    </nav>
    <!-- Keyed so details views are recreated when only the route param changes -->
    <RouterView :key="$route.path" />
  </div>
</template>

<style scoped>
.header {
  display: flex;
  align-items: baseline;
  gap: 12px;
}

h2 {
  margin: 0 0 12px;
}

.engine {
  color: var(--secondary-text-color);
  font-size: 0.9em;
}

.engine.error {
  color: var(--danger-color);
}

.tabs {
  display: flex;
  gap: 4px;
  border-bottom: var(--border);
  margin-bottom: 16px;
}

.tab {
  padding: 8px 16px;
  color: var(--text-color);
  text-decoration: none;
  border-bottom: 2px solid transparent;
}

.tab.active {
  border-bottom-color: var(--primary-color);
}
</style>
