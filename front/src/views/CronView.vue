<script setup lang="ts">
import { mobile } from '@/utils/mobile'
import RowActions from '@/components/RowActions.vue'
import { downloadUrl } from '@/api/files'
import { PhArrowsClockwise } from '@phosphor-icons/vue'
import { computed, onMounted, ref } from 'vue'
import { getCronTables, type CronTables } from '@/api/cron'
import type { ApiErrorResponse } from '@/api/client'
import { describeSchedule } from '@/utils/cron'
import { formatDate, formatRelativeTime } from '@/utils/time'
import ErrorMessage from '@/components/ErrorMessage.vue'
import LoaderBlock from '@/components/LoaderBlock.vue'

const tables = ref<CronTables>()
const error = ref<ApiErrorResponse>()
const loading = ref(false)

async function refresh() {
  loading.value = true
  try {
    tables.value = await getCronTables()
    error.value = undefined
  } catch (e) {
    error.value = e as ApiErrorResponse
  } finally {
    loading.value = false
  }
}

onMounted(refresh)

/** Soonest first, jobs without a next run (@reboot, invalid) last */
const jobs = computed(() =>
  [...(tables.value?.jobs ?? [])].sort(
    (a, b) => (a.nextRun ?? Infinity) - (b.nextRun ?? Infinity) || a.source.localeCompare(b.source),
  ),
)

const PERIOD_ORDER = ['hourly', 'daily', 'weekly', 'monthly']
const scripts = computed(() =>
  [...(tables.value?.scripts ?? [])].sort(
    (a, b) =>
      PERIOD_ORDER.indexOf(a.period) - PERIOD_ORDER.indexOf(b.period) ||
      a.path.localeCompare(b.path),
  ),
)

function anacronPeriod(period: string): string {
  if (period.startsWith('@')) return describeSchedule(period) || period
  return period === '1' ? 'Every day' : `Every ${period} days`
}
</script>

<template>
  <div class="cron">
    <div class="toolbar">
      <h3>Jobs</h3>
      <button class="secondary refresh" aria-label="Refresh" :disabled="loading" @click="refresh">
        <PhArrowsClockwise weight="duotone" :size="15" /><span v-if="!mobile">Refresh</span>
      </button>
    </div>

    <ErrorMessage :error="error" @dismiss="error = undefined" />

    <template v-if="tables">
      <div v-for="warning in tables.warnings" :key="warning" class="notice">{{ warning }}</div>

      <section>
        <table class="data-table compact jobs">
          <thead>
            <tr>
              <th title="As written in the crontab: minute, hour, day of month, month, day of week">
                Schedule
              </th>
              <th>Next run</th>
              <th title="User the command runs as">User</th>
              <th>Command</th>
              <th title="File the job is defined in">Source</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="job in jobs" :key="`${job.source}:${job.line}`">
              <td class="nowrap">
                <div class="mono" :title="describeSchedule(job.schedule)">{{ job.schedule }}</div>
                <div v-if="job.error" class="invalid">{{ job.error }}</div>
              </td>
              <td class="nowrap">
                <span v-if="job.nextRun" :title="formatDate(job.nextRun)">
                  {{ formatRelativeTime(job.nextRun) }}
                </span>
                <span v-else class="muted">-</span>
              </td>
              <td>{{ job.user }}</td>
              <td class="mono command">{{ job.command }}</td>
              <td class="muted nowrap">{{ job.source }}:{{ job.line }}</td>
            </tr>
            <tr v-if="jobs.length === 0">
              <td colspan="5" class="muted">No jobs</td>
            </tr>
          </tbody>
        </table>
      </section>

      <section v-if="scripts.length">
        <h3
          title="Scripts run by run-parts. On most systems hourly ones are started by cron, the others by anacron"
        >
          Periodic scripts
        </h3>
        <table class="data-table">
          <thead>
            <tr>
              <th>Period</th>
              <th>Script</th>
              <th></th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="script in scripts" :key="script.path">
              <td class="capitalize">{{ script.period }}</td>
              <td class="mono script">{{ script.path }}</td>
              <td class="num">
                <span v-if="!script.executable" class="invalid">Not executable, skipped</span>
                <RowActions :label="script.path">
                  <RouterLink
                    :to="{
                      path: '/files',
                      query: { path: script.path.slice(0, script.path.lastIndexOf('/')) },
                    }"
                    >Open containing folder</RouterLink
                  >
                  <a :href="downloadUrl(script.path)" download>Download</a>
                </RowActions>
              </td>
            </tr>
          </tbody>
        </table>
      </section>

      <section v-if="tables.anacron.length">
        <h3
          title="Anacron runs jobs once per period, catching up on runs missed while the machine was off. See /etc/anacrontab"
        >
          Anacron
        </h3>
        <table class="data-table compact anacron">
          <thead>
            <tr>
              <th>Job</th>
              <th>Period</th>
              <th title="Minutes anacron waits after it starts before running the job">Delay</th>
              <th>Command</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="job in tables.anacron" :key="job.id">
              <td>{{ job.id }}</td>
              <td>{{ anacronPeriod(job.period) }}</td>
              <td>{{ job.delay }} min</td>
              <td class="mono command">{{ job.command }}</td>
            </tr>
          </tbody>
        </table>
      </section>
    </template>
    <LoaderBlock v-else-if="!error" />
  </div>
</template>

<style scoped>
.toolbar {
  justify-content: space-between;
}
section h3 {
  margin: 16px 0 10px;
}
td:first-child {
  width: 15%;
}
td.script {
  width: 75%;
}
td:nth-child(2):not(.script) {
  width: 14%;
  color: var(--secondary-text-color);
}
td:not(:last-child),
td.command {
  font-family: var(--monospace-font);
}
/* Same look as ErrorMessage, in the info color */
.notice {
  padding: 8px 12px;
  border: var(--border-size) solid var(--info-color);
  border-radius: var(--border-radius);
}

.command {
  width: 38%;
  word-break: break-all;
}

.nowrap {
  white-space: nowrap;
}

.small {
  font-size: 0.85em;
}

.muted {
  color: var(--secondary-text-color);
}

.invalid {
  color: var(--danger-color);
  font-size: 0.85em;
}

.capitalize {
  text-transform: capitalize;
}
@media (max-width: 700px) {
  .compact {
    --columns: 42% 23% 35%;
    padding-right: 0;
  }
  .jobs {
    --row-height: 75px;
  }
  .compact th:nth-child(n + 4) {
    display: none;
  }
  .compact tr :nth-child(n + 4) {
    grid-column: 1/-1;
    padding-right: 10px;
  }
  .jobs tr :nth-child(2) {
    grid-column: 3;
    grid-row: 1;
    text-align: right;
    padding-right: 10px;
  }
  .jobs tr :nth-child(3) {
    grid-column: 2;
    grid-row: 1;
  }
  .jobs tr :nth-child(5) {
    font-size: 11px;
  }
  td.script {
    overflow-wrap: anywhere;
    width: auto;
  }
  td.num {
    white-space: normal;
  }

  table.compact tr td:nth-child(n) {
    width: auto;
    white-space: normal;
  }
}
</style>
