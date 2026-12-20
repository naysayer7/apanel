<script setup lang="ts">
import CoreUsage from './CoreUsage.vue'
defineProps<{ cpuUsage: number[] | undefined }>()
</script>
<template>
  <section>
    <h4>
      CPU usage
      <template v-if="cpuUsage?.length"
        ><span class="good"
          >{{ (cpuUsage.reduce((a, b) => a + b, 0) / cpuUsage.length).toFixed(1) }}%</span
        ><small class="muted">{{ cpuUsage.length }} threads</small></template
      >
    </h4>
    <div class="cores">
      <CoreUsage v-for="(value, i) in cpuUsage" :key="i" :core-index="i" :value="value" />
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
</style>
