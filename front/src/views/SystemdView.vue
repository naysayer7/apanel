<script setup lang="ts">
import RowActions from '@/components/RowActions.vue'
import { mobile } from '@/utils/mobile'
import SearchField from '@/components/SearchField.vue'
import { PhArrowsClockwise } from '@phosphor-icons/vue'
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  getServices,
  getUnitFileStates,
  serviceAction,
  type Scope,
  type Service,
  type ServiceAction,
} from '@/api/systemd'
import type { ApiErrorResponse } from '@/api/client'
import { useAction, useInterval } from '@/utils/hooks'
import { serviceLink, stateIndicator, stateLabel } from '@/utils/systemd'
import ErrorMessage from '@/components/ErrorMessage.vue'
import LoaderBlock from '@/components/LoaderBlock.vue'
import StatusIndicator from '@/components/StatusIndicator.vue'

type StateFilter = 'all' | 'active' | 'failed' | 'inactive'

const route = useRoute()
const router = useRouter()

const services = ref<Service[]>()
const loadError = ref<ApiErrorResponse>()
// Separate from loadError, so that a refresh doesn't hide a failed action
const { error, run } = useAction()
const search = ref('')
const stateFilter = ref<StateFilter>('all')
const pending = ref(new Set<string>())

/** The scope is kept in the URL, so that the details' back link returns to it */
const scope = computed<Scope>(() => (route.query.scope === 'user' ? 'user' : 'system'))

async function load() {
  const requested = scope.value
  try {
    const result = await getServices(requested)
    // A slow answer for the other scope must not replace the list
    if (requested === scope.value) {
      services.value = result
      loadError.value = undefined
    }
  } catch (e) {
    loadError.value = e as ApiErrorResponse
  }
}

useInterval(load, 5000, true)

/**
 * Startup states by name. systemd takes most of a second for them, so they aren't polled:
 * they load with the page, on Refresh, and are re-read after enabling or disabling.
 */
const startup = ref<Record<string, string>>()
let startupId = 0

async function loadStartup() {
  const id = ++startupId
  startup.value = undefined
  try {
    const states = await getUnitFileStates(scope.value)
    if (id === startupId) startup.value = states
  } catch (e) {
    if (id === startupId) loadError.value = e as ApiErrorResponse
  }
}

loadStartup()

function refresh() {
  load()
  loadStartup()
}

watch(scope, () => {
  services.value = undefined
  refresh()
})

function setScope(value: Scope) {
  router.replace({ query: { ...route.query, scope: value === 'system' ? undefined : value } })
}

const filtered = computed(() => {
  const query = search.value.trim().toLowerCase()
  return (services.value ?? []).filter((s) => {
    if (stateFilter.value === 'active' && s.active !== 'active') return false
    if (stateFilter.value === 'failed' && s.active !== 'failed') return false
    if (stateFilter.value === 'inactive' && s.active !== 'inactive') return false
    return (
      !query || s.name.toLowerCase().includes(query) || s.description.toLowerCase().includes(query)
    )
  })
})

const counts = computed(() => {
  const list = services.value ?? []
  return {
    total: list.length,
    running: list.filter((s) => s.active === 'active').length,
    failed: list.filter((s) => s.active === 'failed').length,
  }
})

function isRunning(s: Service) {
  return ['active', 'activating', 'reloading'].includes(s.active)
}

async function act(s: Service, action: ServiceAction) {
  if (action === 'stop' || action === 'restart') {
    const warning = s.self
      ? `\n\nThis is the panel's own service: ${action === 'stop' ? 'the panel will stop and this page stop working' : 'the panel will restart'}.`
      : ''
    if (!confirm(`${action === 'stop' ? 'Stop' : 'Restart'} ${s.name}?${warning}`)) return
  }
  pending.value.add(s.name)
  await run(() => serviceAction(scope.value, s.name, action))
  pending.value.delete(s.name)
  load()
}
</script>

<template>
  <div class="systemd">
    <div class="toolbar">
      <div
        class="segmented"
        :class="{ user: scope === 'user' }"
        role="radiogroup"
        aria-label="Service manager"
      >
        <button
          v-for="option in ['system', 'user'] as const"
          :key="option"
          role="radio"
          :aria-checked="scope === option"
          :class="['secondary', { checked: scope === option }]"
          :title="
            option === 'user' ? 'Services of the user the panel runs as' : 'Services of the system'
          "
          @click="setScope(option)"
        >
          {{ option === 'system' ? 'System' : 'User' }}
        </button>
      </div>
      <span v-if="services" class="muted">
        {{ counts.total }} services · {{ counts.running }} running
        <template v-if="counts.failed">
          ·
          <a href="#" class="failed" @click.prevent="stateFilter = 'failed'"
            >{{ counts.failed }} failed</a
          >
        </template>
      </span>

      <button
        class="secondary refresh"
        aria-label="Refresh"
        :disabled="!startup"
        title="States refresh every 5 seconds. Startup states are read again on Refresh"
        @click="refresh"
      >
        <PhArrowsClockwise weight="duotone" :size="15" /><span v-if="!mobile">Refresh</span>
      </button>
    </div>
    <div class="toolbar">
      <SearchField v-model="search" placeholder="Name or description..." />
      <select v-model="stateFilter" aria-label="State">
        <option value="all">All states</option>
        <option value="active">Running</option>
        <option value="failed">Failed</option>
        <option value="inactive">Inactive</option>
      </select>
    </div>

    <ErrorMessage :error="loadError" @dismiss="loadError = undefined" />
    <ErrorMessage :error="error" @dismiss="error = undefined" />

    <table v-if="services" class="data-table compact">
      <thead>
        <tr>
          <th>Name</th>
          <th>Description</th>
          <th
            title="active: running or done (oneshot). failed: crashed or exited with an error. inactive: stopped"
          >
            State
          </th>
          <th
            title="enabled: starts at boot or when needed. disabled: only when started by hand or by another unit. static: has no install section, started by other units. masked: can't be started. Read when the page opens and on Refresh"
          >
            Startup
          </th>
          <th class="num">Actions</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="s in filtered" :key="s.name">
          <td class="name">
            <RouterLink :to="serviceLink(scope, s.name)">{{ s.name }}</RouterLink>
            <span v-if="s.self" class="badge" title="The panel itself runs in this service"
              >panel</span
            >
          </td>
          <td class="muted">{{ s.description !== s.name ? s.description : '' }}</td>
          <td
            class="nowrap"
            :class="{
              good: s.active === 'active',
              failed: s.active === 'failed',
              muted: s.active === 'inactive',
            }"
            :title="stateLabel(s.active, s.sub)"
          >
            <StatusIndicator :state="stateIndicator(s.active)" />{{
              s.sub === 'running' ? 'Running' : s.active[0]?.toUpperCase() + s.active.slice(1)
            }}
          </td>
          <td v-if="!startup" class="muted">...</td>
          <td v-else :class="['nowrap mono', { muted: startup[s.name] !== 'enabled' }]">
            {{ startup[s.name] || '-' }}
          </td>
          <td class="menu">
            <RowActions
              inline
              :label="s.name"
              :properties="[
                ['State', stateLabel(s.active, s.sub)],
                ['Scope', scope],
                ['Description', s.description],
                ['Startup', startup?.[s.name]],
              ]"
            >
              <button v-if="isRunning(s)" :disabled="pending.has(s.name)" @click="act(s, 'stop')">
                Stop
              </button>
              <button
                v-else
                :disabled="pending.has(s.name) || s.load === 'masked'"
                @click="act(s, 'start')"
              >
                Start
              </button>
              <button
                class="secondary"
                :disabled="pending.has(s.name) || s.load === 'masked'"
                @click="act(s, 'restart')"
              >
                Restart
              </button>
            </RowActions>
          </td>
        </tr>
        <tr v-if="filtered.length === 0">
          <td colspan="5" class="muted">No services</td>
        </tr>
      </tbody>
    </table>
    <LoaderBlock v-else-if="!loadError" />
  </div>
</template>

<style scoped>
.toolbar .muted {
  margin-left: auto;
}
.toolbar label {
  width: 280px;
}
.segmented {
  display: grid;
  grid-template-columns: 1fr 1fr;
  position: relative;
  isolation: isolate;
  background: var(--bg-color);
  border-radius: var(--border-radius);
  box-shadow: inset 0 0 0 1px var(--control-border);
}
.segmented::before {
  content: '';
  position: absolute;
  inset: 0 50% 0 0;
  z-index: -1;
  background: var(--primary-color);
  transition: transform var(--transition-duration) ease-in-out;
}
.segmented.user::before {
  transform: translateX(100%);
}

.segmented button.secondary {
  min-width: 74px;
  border-radius: 0;
  border: none;
  background: transparent;
  transition: color var(--transition-duration) ease-in-out;
}

.segmented button:not(.checked):hover {
  background: var(--hover-bg-color);
}

.segmented button.secondary.checked {
  background: transparent;
  color: var(--on-accent-color);
}

.name {
  width: 24%;
  overflow-wrap: anywhere;
}
td:nth-child(2) {
  width: 38%;
  overflow-wrap: anywhere;
}
.badge {
  margin-left: 8px;
  padding: 0 6px;
  font-size: 0.8em;
  border: var(--border-size) solid var(--info-color);
  color: var(--info-color);
  border-radius: var(--border-radius);
}

.failed {
  color: var(--danger-color);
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
@media (max-width: 700px) {
  .toolbar label {
    flex: 1;
  }
  .segmented button.secondary {
    min-width: 0;
    padding: 0 12px;
  }
  .toolbar .muted {
    flex: 1;
    text-align: right;
    font-size: 11px;
  }
  table {
    --columns: minmax(0, 1fr) 90px 42px;
  }
  th:nth-child(2),
  th:nth-child(n + 4) {
    display: none;
  }
  tr td:nth-child(2) {
    grid-column: 1;
    grid-row: 2;
    width: auto;
  }
  tr td:nth-child(4) {
    grid-column: 2;
    grid-row: 2;
    color: var(--secondary-text-color);
    font-size: 11px;
  }
  tr td:nth-child(-n + 2) {
    padding-right: 6px;
  }
  td.name {
    font-size: 13px;
    font-weight: 500;
  }

  tr td.name {
    width: auto;
  }
}
</style>
