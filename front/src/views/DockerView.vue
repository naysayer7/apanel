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
    <nav class="tabs">
      <RouterLink
        v-for="tab in tabs"
        :key="tab.path"
        :to="tab.path"
        :class="['tab', { active: $route.path.startsWith(tab.path) }]"
      >
        {{ tab.name }}
      </RouterLink>
      <div class="header">
        <span
          v-if="engine"
          class="engine dot online mono"
          :title="`v${engine.version} · API ${engine.apiVersion}`"
        >
          {{ engine.host }}
        </span>
        <span v-else-if="engineError" class="engine error" :title="engineError">Not connected</span>
      </div>
    </nav>
    <!-- Keyed so details views are recreated when only the route param changes -->
    <RouterView :key="$route.path" />
  </div>
</template>

<style scoped>
.header {
  display: flex;
  margin-left: auto;
  align-items: center;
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
  gap: 18px;
  flex-wrap: wrap;
  border-bottom: var(--border);
  margin-bottom: 10px;
}

.tab {
  padding: 7px 9px;
  font-weight: 600;
  font-size: 13px;
  color: var(--secondary-text-color);
  text-decoration: none;
  border-bottom: 2px solid transparent;
}

.tab.active {
  color: var(--accent-text-color);
  border-bottom-color: var(--primary-color);
}
@media (max-width: 700px) {
  .tabs {
    gap: 0;
    justify-content: space-between;
  }
  .tab {
    padding: 10px 2px;
    text-align: center;
    flex: auto;
    font-size: clamp(11px, 3.3vw, 13px);
  }
  .header {
    position: absolute;
    right: 12px;
    top: 21px;
    max-width: 65%;
  }
  .engine {
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    font-size: 12px;
  }
}
</style>
