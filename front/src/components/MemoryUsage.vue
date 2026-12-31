<script setup lang="ts">
import type { MemoryStats } from '@/api/system-stats'
import ProgressBar from './ProgressBar.vue'
import { formatBytes } from '@/utils/string'
defineProps<{ compact: boolean; stats: MemoryStats | undefined }>()
</script>
<template>
  <section :class="{ compact }">
    <h4>
      Memory <span v-if="stats" class="good">{{ stats.usedPercent.toFixed(1) }}%</span>
    </h4>
    <template v-if="stats">
      <div class="muted">
        <strong>{{ (stats.used / 2 ** 30).toFixed(2) }}</strong> /
        {{ +(stats.total / 2 ** 30).toFixed(1) }} GiB
      </div>
      <ProgressBar class="good" :value="stats.usedPercent" />
      <footer class="muted">
        Swap
        <span class="mono"
          >{{ formatBytes(stats.swapTotal - stats.swapFree) }} /
          {{ formatBytes(stats.swapTotal) }}</span
        >
      </footer>
    </template>
  </section>
</template>
<style scoped>
span {
  float: right;
  font-size: 12px;
}
strong {
  font-size: 24px;
  font-weight: 600;
  color: var(--text-color);
  margin-right: 6px;
}
.track {
  height: 8px;
  margin: 5px 0 16px;
}
.muted {
  margin-top: 4px;
}
.mono {
  color: var(--text-color);
}
@media (max-width: 700px) {
  .compact strong {
    font: inherit;
    margin: 0;
  }
  .compact div.muted {
    font: 13px var(--monospace-font);
    margin-top: 11px;
    color: inherit;
  }
  .compact .track {
    margin: 10px 0 4px;
  }
  .compact footer,
  .compact .mono {
    font-size: 11px;
    color: var(--secondary-text-color);
  }
  .compact .mono {
    font-family: inherit;
    float: none;
  }
}
</style>
