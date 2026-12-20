<script setup lang="ts">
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
</script>
<template>
  <aside>
    <BrandLogo class="logo" />
    <nav>
      <RouterLink
        v-for="[name, path, icon, light, dark] in items"
        :key="path"
        :to="'/' + path"
        :title="name"
        :aria-label="name"
        :class="{ active: $route.path.split('/')[1] === path }"
        :style="{ '--tint': 'light-dark(' + light + ',' + dark + ')' }"
      >
        <component :is="icon" weight="duotone" :size="20" /><span>{{ name }}</span>
      </RouterLink>
    </nav>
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
a:last-child {
  margin-top: auto;
  position: relative;
}
a:last-child::before {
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
@media (max-width: 850px) {
  aside :deep(span) {
    display: none;
  }
  .logo {
    padding: 0 11px;
  }
}
</style>
