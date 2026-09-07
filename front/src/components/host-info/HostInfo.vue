<script lang="ts" setup>
import type { HostInfoResponse } from '@/api/host-info';
import { useInterval } from '@/utils/hooks';
import { ref, watch } from 'vue';

const props = defineProps<{
  info: HostInfoResponse | undefined
}>()

const uptime = ref<string>('...');

useInterval(() => {
  uptime.value = calculateUptime()
}, 1000)

watch(() => props.info, () => {
  uptime.value = calculateUptime()
}, { immediate: true })


function calculateUptime(): string {
  if (!props.info) {
    return '...'
  }
  const currentTime = Math.floor(Date.now() / 1000)
  const seconds = currentTime - props.info.bootTime
  const days = Math.floor(seconds / (3600 * 24))
  const hours = Math.floor((seconds % (3600 * 24)) / 3600)
  const minutes = Math.floor((seconds % 3600) / 60)
  const secs = Math.floor(seconds % 60)

  return `${days}d ${hours}h ${minutes}m ${secs}s`
}
</script>

<template>
  <div class="host-info-wrapper">
    <div class="item">
      <span class="label">Hostname: </span>
      <span class="value">{{ props.info?.hostname || '...' }}</span>
    </div>
    <div class="item">
      <span class="label">OS: </span>
      <span class="value">{{ props.info?.os || '...' }}, {{ props.info?.platform || '...' }} {{
        props.info?.platformVersion }}</span>
    </div>
    <div class="item">
      <span class="label">Kernel: </span>
      <span class="value">{{ props.info?.kernelVersion || '...' }} {{ props.info?.kernelArch }}</span>
    </div>
    <div class="item">
      <span class="label">Uptime: </span>
      <span class="value">{{ uptime }}</span>
    </div>
  </div>
</template>

<style scoped></style>
