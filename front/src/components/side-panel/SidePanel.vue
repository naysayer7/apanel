<script setup lang="ts">
import { mobile, primarySections } from '@/utils/mobile'
import { ref } from 'vue'
import { PhDotsThree } from '@phosphor-icons/vue'
import BottomSheet from '../BottomSheet.vue'
import {
  PhPulse,
  PhFolderOpen,
  PhNetwork,
  PhThermometerSimple,
  PhHardDrives,
  PhClockCountdown,
  PhCube,
  PhGear,
} from '@phosphor-icons/vue'
import BrandLogo from '../BrandLogo.vue'

const open = ref(false)

const items = [
  ['Processes', 'processes', PhPulse, '#078953', '#48d99c'],
  ['Files', 'files', PhFolderOpen, '#0786cf', '#5bc5ff'],
  ['Network', 'network', PhNetwork, '#8441d8', '#b493ff'],
  ['Sensors', 'sensors', PhThermometerSimple, '#d96b08', '#ffab50'],
  ['Services', 'systemd', PhHardDrives, '#505adc', '#8d9eff'],
  ['Cron', 'cron', PhClockCountdown, '#dc4a48', '#ff807c'],
  ['Docker', 'docker', PhCube, '#0871db', '#51abff'],
  ['Settings', 'settings', PhGear, '#536071', '#b1bccd'],
] as const
const primary = items.filter(([, path]) => primarySections.includes(path))
const extra = items.filter((item) => !primary.includes(item))
</script>
<template>
  <aside>
    <BrandLogo v-if="!mobile" class="logo" />
    <nav>
      <RouterLink
        v-for="[name, path, icon, light, dark] in mobile ? primary : items"
        :key="path"
        :to="'/' + path"
        :title="name"
        :aria-label="name"
        :class="{ active: $route.path.split('/')[1] === path }"
        :style="{ '--tint': 'light-dark(' + light + ',' + dark + ')' }"
      >
        <component :is="icon" weight="duotone" :size="mobile ? 22 : 20" /><span>{{ name }}</span>
      </RouterLink>
      <button
        v-if="mobile"
        :class="{ active: extra.some(([, path]) => $route.path.split('/')[1] === path) }"
        @click="open = true"
      >
        <PhDotsThree weight="duotone" :size="22" />More
      </button>
    </nav>
    <BottomSheet v-if="mobile && open" title="More" @close="open = false">
      <RouterLink
        class="destination"
        v-for="[name, path, icon, light, dark] in extra"
        :key="path"
        :to="'/' + path"
        :style="{ '--tint': 'light-dark(' + light + ',' + dark + ')' }"
        ><component :is="icon" weight="duotone" :size="22" />{{ name }}</RouterLink
      >
    </BottomSheet>
  </aside>
</template>
<style scoped>
aside {
  width: var(--panel-width);
  height: 100dvh;
  background: var(--bg-color);
  border-right: var(--border);
  display: flex;
  flex-direction: column;
  overflow: auto;
  flex: none;
}
.logo {
  padding: 0 14px;
  min-height: 50px;
  border-bottom: var(--border);
}
nav {
  display: flex;
  flex: 1;
  flex-direction: column;
  gap: 4px;
  padding: 12px 6px 8px;
}
a {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 0 8px;
  height: 32px;
  flex: none;
  color: inherit;
  font-size: 13px;
  font-weight: 500;
  border-radius: 2px;
}
nav :is(a, button) {
  transition:
    background-color var(--transition-duration),
    color var(--transition-duration);
}
nav a:last-child {
  margin-top: auto;
  position: relative;
}
nav a:last-child::before {
  content: '';
  position: absolute;
  inset: -9px -6px auto;
  border-top: var(--border);
}
a:hover,
.active {
  background: light-dark(
    color-mix(in srgb, var(--tint) 11%, transparent),
    color-mix(in srgb, var(--tint) 16%, transparent)
  );
  text-decoration: none;
}
svg {
  color: var(--tint);
}
.active {
  color: light-dark(color-mix(in srgb, var(--tint) 75%, black), var(--tint));
  font-weight: 600;
}
@media (701px <= width <= 850px) {
  aside :deep(span) {
    display: none;
  }
  .logo {
    padding: 0 11px;
  }
}
@media (max-width: 700px) {
  aside {
    height: auto;
    flex: none;
    width: 100%;
    border: 0;
    border-top: var(--border);
    padding-bottom: env(safe-area-inset-bottom);
  }
  nav {
    flex-direction: row;
    gap: 2px;
    padding: 6px;
    min-height: 63px;
  }
  nav a,
  nav button {
    display: flex;
    flex: 1;
    align-items: center;
    justify-content: center;
    flex-direction: column;
    height: 50px;
    gap: 3px;
    padding: 0;
    background: transparent;
    color: inherit;
    font-weight: 500;
    font-size: 11px;
    border: 0;
  }
  nav .active {
    background: color-mix(in srgb, var(--tint) 12%, transparent);
    color: light-dark(color-mix(in srgb, var(--tint) 75%, black), var(--tint));
    font-weight: 600;
  }
  nav button {
    --tint: var(--secondary-text-color);
  }
  nav button:hover:enabled {
    background: var(--hover-bg-color);
  }
}
</style>
