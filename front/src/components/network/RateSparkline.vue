<script setup lang="ts">
import { computed, ref } from 'vue'
import { formatBytes } from '@/utils/string'

const props = defineProps<{
  /** Bytes per second, oldest first, one per second */
  rx: number[]
  tx: number[]
  /** Number of samples the width stands for */
  size?: number
}>()

const WIDTH = 142
const HEIGHT = 28
// Room for the 2px stroke at the edges
const PAD = 2

const size = computed(() => props.size ?? 60)
const max = computed(() => Math.max(1, ...props.rx, ...props.tx))
const hovered = ref<number>()

/** X of the i-th sample: the newest one is on the right edge */
function x(i: number, length: number) {
  return ((size.value - length + i) / (size.value - 1)) * WIDTH
}

function y(value: number) {
  return HEIGHT - PAD - (value / max.value) * (HEIGHT - PAD * 2)
}

function points(values: number[]) {
  return values.map((v, i) => `${x(i, values.length).toFixed(1)},${y(v).toFixed(1)}`).join(' ')
}

function onMove(event: MouseEvent) {
  const rect = (event.currentTarget as SVGElement).getBoundingClientRect()
  const slot = Math.round(((event.clientX - rect.left) / rect.width) * (size.value - 1))
  const index = slot - (size.value - props.rx.length)
  hovered.value = index >= 0 && index < props.rx.length ? index : undefined
}

const tooltip = computed(() => {
  const i = hovered.value
  if (i === undefined) return undefined
  const ago = props.rx.length - 1 - i
  return {
    x: x(i, props.rx.length),
    rx: props.rx[i] ?? 0,
    tx: props.tx[i] ?? 0,
    when: ago === 0 ? 'now' : `${ago}s ago`,
  }
})
</script>

<template>
  <div class="sparkline">
    <svg
      :viewBox="`0 0 ${WIDTH} ${HEIGHT}`"
      :width="WIDTH"
      :height="HEIGHT"
      role="img"
      :aria-label="`Receive and transmit rate over the last ${size} seconds`"
      @mousemove="onMove"
      @mouseleave="hovered = undefined"
    >
      <line class="baseline" x1="0" :x2="WIDTH" :y1="HEIGHT - 0.5" :y2="HEIGHT - 0.5" />
      <polyline class="rx" :points="points(rx)" />
      <polyline class="tx" :points="points(tx)" />
      <template v-if="tooltip">
        <line class="crosshair" :x1="tooltip.x" :x2="tooltip.x" y1="0" :y2="HEIGHT" />
        <circle class="rx-dot" :cx="tooltip.x" :cy="y(tooltip.rx)" r="2.5" />
        <circle class="tx-dot" :cx="tooltip.x" :cy="y(tooltip.tx)" r="2.5" />
      </template>
    </svg>
    <div v-if="tooltip" class="tooltip" :style="{ left: (tooltip.x / WIDTH) * 100 + '%' }">
      <div><span class="swatch rx-swatch"></span>RX {{ formatBytes(tooltip.rx) }}/s</div>
      <div><span class="swatch tx-swatch"></span>TX {{ formatBytes(tooltip.tx) }}/s</div>
      <div class="when">{{ tooltip.when }}</div>
    </div>
  </div>
</template>

<style scoped>
.sparkline {
  position: relative;
  display: inline-block;
  line-height: 0;
}

svg {
  overflow: visible;
  cursor: crosshair;
}

polyline {
  fill: none;
  stroke-width: 1.5;
  stroke-linejoin: round;
  stroke-linecap: round;
  vector-effect: non-scaling-stroke;
}

.rx {
  stroke: var(--series-rx-color);
}

.tx {
  stroke: var(--series-tx-color);
}

.baseline {
  stroke: var(--border-color);
  stroke-width: 1;
}

.crosshair {
  stroke: var(--secondary-text-color);
  stroke-width: 1;
  stroke-dasharray: 2 2;
}

.rx-dot,
.tx-dot {
  stroke: var(--bg-color);
  stroke-width: 1.5;
}

.rx-dot {
  fill: var(--series-rx-color);
}

.tx-dot {
  fill: var(--series-tx-color);
}

.tooltip {
  position: absolute;
  top: calc(100% + 6px);
  transform: translateX(-45%);
  min-width: 126px;
  z-index: 10;
  padding: 6px 8px;
  white-space: nowrap;
  line-height: 1.4;
  font-size: 12px;
  background-color: var(--lighter-bg-color);
  border: var(--border);
  border-radius: var(--border-radius);
  pointer-events: none;
}

.when {
  color: var(--secondary-text-color);
}
@media (max-width: 700px) {
  svg {
    width: 100%;
    height: auto;
  }
  .tooltip {
    transform: translateX(-90%);
  }
}
</style>

<style>
/* Shared with the legend of the interfaces table */
.swatch {
  display: inline-block;
  width: 10px;
  height: 2px;
  margin-right: 6px;
  vertical-align: middle;
  border-radius: 1px;
}

.rx-swatch {
  background-color: var(--series-rx-color);
}

.tx-swatch {
  background-color: var(--series-tx-color);
}
</style>
