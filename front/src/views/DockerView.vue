<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { mobile } from '@/utils/mobile'
import { getDockerInfo, type DockerEngine } from '@/api/docker/docker'

const tabs = [
  { name: 'Containers', path: '/docker/containers' },
  { name: 'Images', path: '/docker/images' },
  { name: 'Volumes', path: '/docker/volumes' },
  { name: 'Networks', path: '/docker/networks' },
]

const route = useRoute()
const activeTab = computed(() => tabs.findIndex((tab) => route.path.startsWith(tab.path)))
const transition = ref('fade')
watch(
  () => route.path,
  (to, from) => {
    transition.value = to.split('/').length > 3 || from.split('/').length > 3 ? 'screen' : 'fade'
  },
)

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
    <div class="tabs">
      <nav class="tab-strip" :style="{ '--active': activeTab, '--tabs': tabs.length }">
        <RouterLink
          v-for="(tab, index) in tabs"
          :key="tab.path"
          :to="tab.path"
          :class="['tab', { active: index === activeTab }]"
        >
          {{ tab.name }}
        </RouterLink>
      </nav>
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
    </div>
    <div class="panels">
      <RouterView v-slot="{ Component }">
        <Transition :name="transition" :css="mobile || transition === 'fade'">
          <div :key="route.path"><component :is="Component" /></div>
        </Transition>
      </RouterView>
    </div>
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
.tab-strip {
  width: min(100%, 408px);
  border: none;
}

.tab {
  padding: 7px 9px;
  text-align: center;
  font-weight: 600;
  font-size: 13px;
  color: var(--secondary-text-color);
  text-decoration: none;
  border-bottom: 2px solid transparent;
}

.tab.active {
  color: var(--accent-text-color);
}
@media (max-width: 700px) {
  .tab-strip {
    width: 100%;
  }
  .tab {
    padding: 10px 2px;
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
