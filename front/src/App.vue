<script setup lang="ts">
import { PhArrowLeft } from '@phosphor-icons/vue'
import { mobile, sectionIndex } from '@/utils/mobile'
import BrandLogo from './components/BrandLogo.vue'
import { computed, ref, provide, watch, watchEffect } from 'vue'
import { useRoute } from 'vue-router'
import SidePanel from './components/side-panel/SidePanel.vue'
import { Layout } from './router'
import { getHostInfo, type HostInfoResponse } from './api/host-info'
import { useInterval } from './utils/hooks'
const route = useRoute()
const content = ref<HTMLElement>()
const backwards = ref(false)
watch(
  () => route.path,
  (to, from) => {
    const delta = sectionIndex(to) - sectionIndex(from)
    backwards.value = delta < 0 || (delta === 0 && to.split('/').length < from.split('/').length)
    // Docker keeps its tab bar and scroller when the nested route changes.
    if (mobile.value && from.startsWith('/docker/') && to.startsWith('/docker/'))
      content.value?.scrollTo(0, 0)
  },
)
const blank = computed(() => route.meta.layout === Layout.Blank)
const host = ref<HostInfoResponse>()
provide('host', host)
watchEffect(() => {
  const hostname = host.value?.hostname || location.hostname
  document.title = hostname ? `${hostname} - APanel` : 'APanel'
})
const now = ref(Date.now())
useInterval(() => (now.value = Date.now()), 10000)
watch(
  blank,
  async (login, _, onCleanup) => {
    host.value = undefined
    if (login) return
    let active = true
    onCleanup(() => (active = false))
    const info = await getHostInfo().catch(() => undefined)
    if (active) host.value = info
  },
  { immediate: true },
)
const servicePage = computed(() => route.path.startsWith('/systemd/'))
const title = computed(() => {
  const page = route.path.split('/')[1] || ''
  return page === 'systemd' ? 'Services' : page.charAt(0).toUpperCase() + page.slice(1)
})
const uptime = computed(() => {
  const minutes = Math.max(0, Math.floor((now.value / 1000 - (host.value?.bootTime ?? 0)) / 60))
  return (
    Math.floor(minutes / 1440) +
    'd  ' +
    String(Math.floor(minutes / 60) % 24).padStart(2, '0') +
    'h  ' +
    String(minutes % 60).padStart(2, '0') +
    'm'
  )
})
</script>
<template>
  <Transition name="screen" :css="mobile">
    <div v-if="blank" class="login"><RouterView /></div>
    <div v-else class="shell">
      <SidePanel />
      <main>
        <header>
          <RouterLink v-if="mobile" to="/processes"><BrandLogo /></RouterLink>
          <h1 v-else>
            <RouterLink
              v-if="servicePage"
              :to="{
                path: '/systemd',
                query: route.params.scope === 'user' ? { scope: 'user' } : {},
              }"
              aria-label="Back to Services"
              ><PhArrowLeft :size="20"
            /></RouterLink>
            {{ title }}
          </h1>
          <template v-if="host"
            ><span class="dot online mono">{{ host.hostname }}</span
            ><span class="mono muted" title="Uptime">{{ uptime }}</span></template
          >
        </header>
        <div class="viewport" :class="{ backwards }">
          <RouterView v-slot="{ Component }">
            <Transition name="screen" :css="mobile">
              <div class="content" ref="content" :key="route.matched[0]?.path">
                <h1 v-if="mobile && !servicePage && route.path !== '/processes'">{{ title }}</h1>
                <component :is="Component" />
              </div>
            </Transition>
          </RouterView>
        </div>
      </main>
    </div>
  </Transition>
</template>
<style scoped>
.login.screen-leave-active {
  position: absolute;
  inset: 0;
}
.shell.screen-leave-active {
  display: none;
  transition: none;
}
:global(#app) {
  overflow: clip;
}
.shell {
  display: flex;
  max-width: 1920px;
  margin-inline: auto;
  height: 100dvh;
}
main {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
}
header {
  height: 50px;
  flex: none;
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 0 30px 0 12px;
  border-bottom: var(--border);
  background: var(--bg-color);
}
h1,
h1 a {
  display: flex;
  align-items: center;
  gap: 8px;
}
h1 {
  margin-right: auto;
}
.muted {
  border-left: var(--border);
  padding-left: 12px;
  white-space: pre;
}
.viewport {
  flex: 1;
  position: relative;
  overflow: clip;
}
.content {
  position: absolute;
  inset: 0;
  padding: 10px;
  overflow: auto;
}
@media (max-width: 335px) {
  header .muted {
    display: none;
  }
}
@media (max-width: 700px) {
  .shell {
    flex-direction: column-reverse;
  }
  main {
    min-height: 0;
  }
  header {
    padding: 0 12px;
    gap: 12px;
  }
  header a {
    color: inherit;
    margin-right: auto;
  }
  header .dot {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .muted {
    flex: none;
    white-space: nowrap;
  }
  .content {
    padding: 0 12px 14px;
    overflow-wrap: anywhere;
  }
  h1 {
    font-size: 20px;
    line-height: 60px;
  }
}
</style>
