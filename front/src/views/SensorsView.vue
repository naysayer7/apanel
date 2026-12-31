<script setup lang="ts">
import ProgressBar from '@/components/ProgressBar.vue'
import { computed, ref } from 'vue'
import { getSensors, type Sensor, type SensorChip, type SensorType } from '@/api/sensors'
import type { ApiErrorResponse } from '@/api/client'
import { useInterval } from '@/utils/hooks'
import ErrorMessage from '@/components/ErrorMessage.vue'
import LoaderBlock from '@/components/LoaderBlock.vue'

/** Friendly names of common hwmon drivers, matched by prefix */
const CHIP_NAMES: [prefix: string, name: string][] = [
  ['k10temp', 'AMD CPU'],
  ['zenpower', 'AMD CPU'],
  ['coretemp', 'Intel CPU'],
  ['amdgpu', 'AMD GPU'],
  ['radeon', 'AMD GPU'],
  ['nouveau', 'NVIDIA GPU'],
  ['i915', 'Intel GPU'],
  ['xe', 'Intel GPU'],
  ['nvme', 'NVMe SSD'],
  ['drivetemp', 'Disk'],
  ['acpitz', 'ACPI thermal zone'],
  ['BAT', 'Battery'],
  ['ucsi_source_psy', 'USB-C port'],
  ['iwlwifi', 'Wi-Fi'],
  ['nct', 'Motherboard'],
  ['it87', 'Motherboard'],
  ['f71', 'Motherboard'],
  ['asus', 'Motherboard'],
  ['thinkpad', 'Laptop'],
  ['dell_smm', 'Laptop'],
]

const TYPE_LABELS: Record<SensorType, string> = {
  temperature: 'Temperature',
  fan: 'Fan',
  voltage: 'Voltage',
  current: 'Current',
  power: 'Power',
  energy: 'Energy',
  frequency: 'Frequency',
  humidity: 'Humidity',
}

const chips = ref<SensorChip[]>()
const error = ref<ApiErrorResponse>()
const hideZero = ref(false)

useInterval(
  async () => {
    try {
      chips.value = await getSensors()
      error.value = undefined
    } catch (e) {
      error.value = e as ApiErrorResponse
    }
  },
  2000,
  true,
)

const visibleChips = computed(() =>
  (chips.value ?? [])
    .map((chip) => ({
      ...chip,
      sensors: chip.sensors.filter((s) => !hideZero.value || s.value !== 0),
    }))
    .filter((chip) => chip.sensors.length > 0),
)

function chipName(chip: SensorChip): string {
  return CHIP_NAMES.find(([prefix]) => chip.name.startsWith(prefix))?.[1] ?? chip.name
}

/** Battery power and current are signed by direction: the battery's charge or drain */
function isBatteryFlow(chip: SensorChip, s: Sensor): boolean {
  return !!chip.batteryStatus && (s.type === 'power' || s.type === 'current')
}

/** Like format(), with an explicit "+" for a charging battery, so that both directions read as signed */
function formatValue(chip: SensorChip, s: Sensor): string {
  const text = format(s.type, s.value)
  return isBatteryFlow(chip, s) && s.value > 0 ? `+${text}` : text
}

function flowHint(chip: SensorChip, s: Sensor): string | undefined {
  return isBatteryFlow(chip, s) ? 'Positive while charging, negative while discharging' : undefined
}

function format(type: SensorType, value: number): string {
  switch (type) {
    case 'temperature':
      return `${value.toFixed(1)} °C`
    case 'fan':
      return `${Math.round(value)} RPM`
    case 'voltage':
      return `${value.toFixed(3)} V`
    case 'current':
      return `${value.toFixed(3)} A`
    case 'power':
      return `${value.toFixed(2)} W`
    case 'energy':
      return value >= 3600 ? `${(value / 3600).toFixed(2)} Wh` : `${value.toFixed(1)} J`
    case 'frequency':
      return value >= 1e9 ? `${(value / 1e9).toFixed(2)} GHz` : `${(value / 1e6).toFixed(0)} MHz`
    case 'humidity':
      return `${value.toFixed(1)} %`
  }
}

function limits(s: Sensor): string {
  return [
    s.min !== undefined && `min ${format(s.type, s.min)}`,
    s.max !== undefined && `max ${format(s.type, s.max)}`,
    s.critical !== undefined && `crit ${format(s.type, s.critical)}`,
  ]
    .filter(Boolean)
    .join(' · ')
}

/** Out of limits: shown with a word, not only a color */
function status(s: Sensor): { label: string; level: 'warning' | 'danger' } | undefined {
  if (s.critical !== undefined && s.value >= s.critical)
    return { label: 'Critical', level: 'danger' }
  if (s.max !== undefined && s.value >= s.max) return { label: 'High', level: 'warning' }
  if (s.min !== undefined && s.value < s.min) return { label: 'Low', level: 'warning' }
  if (s.alarm) return { label: 'Alarm', level: 'warning' }
  return undefined
}
function scale(s: Sensor) {
  if (s.critical && s.critical > 0) return s.critical
  if (s.max && s.max > 0) return s.max
  return s.type === 'temperature' || s.type === 'humidity'
    ? 100
    : s.type === 'fan'
      ? 2400
      : undefined
}
</script>

<template>
  <div class="sensors">
    <div class="toolbar">
      <h3>Hardware monitoring</h3>
      <label class="filter">
        <input v-model="hideZero" type="checkbox" />
        Hide zero readings </label
      ><span v-if="chips && !error" class="dot online muted">Updated just now</span>
    </div>

    <ErrorMessage :error="error" @dismiss="error = undefined" />

    <div v-if="chips" class="grid">
      <section v-for="chip in visibleChips" :key="chip.name + chip.device" class="chip">
        <header>
          <h3>{{ chipName(chip) }}</h3>
          <div class="muted small mono">
            {{ [chip.batteryStatus, chip.name, chip.device].filter(Boolean).join(' · ') }}
          </div>
        </header>
        <table class="data-table">
          <tbody>
            <tr v-for="s in chip.sensors" :key="s.id">
              <td>
                <div>{{ s.label || TYPE_LABELS[s.type] }}</div>
                <div v-if="limits(s)" class="muted small">{{ limits(s) }}</div>
              </td>
              <td class="gauge">
                <ProgressBar
                  v-if="scale(s)"
                  :title="'Scale: ' + format(s.type, scale(s)!)"
                  :value="(100 * Math.abs(s.value)) / scale(s)!"
                  :class="
                    status(s)?.level ||
                    (s.type === 'fan'
                      ? 'good'
                      : s.type === 'temperature' && s.value >= 60
                        ? 'warning'
                        : 'normal')
                  "
                />
              </td>
              <td class="value mono" :title="flowHint(chip, s)">{{ formatValue(chip, s) }}</td>
              <td v-if="status(s)" class="status">
                <span v-if="status(s)" :class="['badge', status(s)!.level]">
                  {{ status(s)!.label }}
                </span>
              </td>
            </tr>
          </tbody>
        </table>
      </section>
      <div v-if="visibleChips.length === 0" class="muted">
        No sensors found. Hardware sensors need their kernel drivers loaded (e.g. k10temp, coretemp,
        nct6775); <code>sensors-detect</code> from lm_sensors can find them.
      </div>
    </div>
    <LoaderBlock v-else-if="!error" />
  </div>
</template>

<style scoped>
.filter {
  margin-left: auto;
}
.grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
}
@media (max-width: 980px) {
  .grid {
    grid-template-columns: 1fr;
  }
}
.chip {
  background: var(--bg-color);
  border: var(--border);
  border-radius: 2px;
}
header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 11px;
  border-bottom: var(--border);
}
.chip table,
.chip td {
  border: none;
}
.chip td {
  height: 39px;
}
.chip tbody tr:nth-child(even) {
  background: transparent;
}
.gauge {
  width: 47%;
}
.value {
  width: 110px;
}
.warning {
  color: var(--warning-color);
}
.danger {
  color: var(--danger-color);
}
.normal {
  color: var(--accent-text-color);
}
.value {
  text-align: right;
  white-space: nowrap;
}

.status {
  width: 1%;
  white-space: nowrap;
}

.badge {
  padding: 0 6px;
  font-size: 0.8em;
  border: var(--border-size) solid currentColor;
  border-radius: var(--border-radius);
}

.badge.warning {
  color: var(--warning-color);
}

.badge.danger {
  color: var(--danger-color);
}

.small {
  font-size: 0.85em;
}

.muted {
  color: var(--secondary-text-color);
}
@media (max-width: 700px) {
  .toolbar h3 {
    display: none;
  }
  .filter {
    margin: 0;
  }
  .toolbar .online {
    position: absolute;
    top: 22px;
    right: 14px;
  }
  .chip {
    min-width: 0;
  }
  .chip td {
    height: 31px;
    padding: 4px 6px;
  }
  .chip td:first-child {
    padding-left: 11px;
  }
  .chip td:last-child {
    padding-right: 11px;
  }
  header {
    gap: 8px;
  }
  .small {
    font-size: 11px;
  }
  .gauge {
    width: 44%;
  }
  .value {
    width: 24%;
  }
}
</style>
