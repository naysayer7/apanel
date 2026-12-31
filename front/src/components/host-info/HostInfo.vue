<script setup lang="ts">
import { inject, type Ref } from 'vue'
import type { HostInfoResponse } from '@/api/host-info'
const info = inject<Ref<HostInfoResponse | undefined>>('host')
</script>
<template>
  <section>
    <h4>System</h4>
    <dl v-if="info">
      <dt>Hostname</dt>
      <dd>{{ info.hostname }}</dd>
      <dt>OS</dt>
      <dd>{{ info.platform || info.os }} {{ info.platformVersion }}</dd>
      <dt>Kernel</dt>
      <dd>{{ info.kernelVersion }}</dd>
      <dt>Architecture</dt>
      <dd>{{ info.kernelArch }}</dd>
    </dl>
    <span v-else class="muted">—</span>
  </section>
</template>
<style scoped>
dl {
  display: grid;
  grid-template-columns: 90px 1fr;
  gap: 4px 0;
  margin: 6px 0 0;
}
dt {
  color: var(--secondary-text-color);
}
dd {
  margin: 0;
  font-family: var(--monospace-font);
  overflow-wrap: anywhere;
}
@media (max-width: 700px) {
  dl {
    font-size: 13px;
    row-gap: 11px;
  }
  dd {
    text-align: right;
  }
}
</style>
