<script setup lang="ts">
import LoaderBlock from '../LoaderBlock.vue'
import CoreUsage from './CoreUsage.vue'

const { cpuUsage } = defineProps<{
  cpuUsage: number[] | undefined
}>()
</script>

<template>
  <LoaderBlock v-if="!cpuUsage" />
  <div v-else class="cpu-usage-wrapper">
    <CoreUsage v-for="(usage, index) in cpuUsage" :key="index" :coreIndex="index" :value="usage" />
  </div>
</template>

<style scoped>
.loader-block,
.cpu-usage-wrapper {
  max-height: 100px;
}

.cpu-usage-wrapper {
  width: 100%;

  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 8px;
}
</style>
