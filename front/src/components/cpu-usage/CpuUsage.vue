<script setup lang="ts">
import CoreUsage from './CoreUsage.vue'
defineProps<{ compact: boolean; cpuUsage: number[] | undefined }>()
</script>
<template>
  <section :class="{ summary: compact }">
    <h4>
      CPU usage
      <template v-if="cpuUsage?.length"
        ><span class="good"
          >{{ (cpuUsage.reduce((a, b) => a + b, 0) / cpuUsage.length).toFixed(1) }}%</span
        ><small class="muted">{{ cpuUsage.length }} threads</small></template
      >
    </h4>
    <div class="cores">
      <CoreUsage
        v-for="(value, i) in cpuUsage"
        :key="i"
        :compact="compact"
        :core-index="i"
        :value="value"
      />
    </div>
  </section>
</template>
<style scoped>
.good {
  margin-left: 12px;
}
small {
  float: right;
  font-weight: 500;
}
.cores {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(88px, 1fr));
  gap: 7px 12px;
  margin-top: 8px;
  max-height: 150px;
  overflow: auto;
}
@media (max-width: 700px) {
  .cores {
    grid-template-columns: repeat(2, 1fr);
    max-height: none;
    gap: 10px 24px;
  }
  .summary {
    display: grid;
    grid-template-columns: 1fr auto;
    gap: 9px;
  }
  .summary h4 {
    display: contents;
  }
  .summary .good {
    grid-column: 2;
    text-align: right;
    margin: 0;
  }
  .summary small {
    grid-row: 3;
    grid-column: 1/-1;
  }
  .summary .cores {
    grid-row: 2;
    grid-column: 1/-1;
    display: flex;
    gap: 1px;
    margin: 0;
  }
}
</style>
