<script setup lang="ts">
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
      <h2>Services</h2>
      <div class="segmented" role="radiogroup" aria-label="Service manager">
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
      <div class="filters">
        <button
          class="secondary"
          :disabled="!startup"
          title="States refresh every 5 seconds. Startup states are read again on Refresh"
          @click="refresh"
        >
          Refresh
        </button>
        <input v-model="search" type="search" placeholder="Name or description..." />
        <select v-model="stateFilter" aria-label="State">
          <option value="all">All states</option>
          <option value="active">Running</option>
          <option value="failed">Failed</option>
          <option value="inactive">Inactive</option>
        </select>
      </div>
    </div>

    <ErrorMessage :error="loadError" @dismiss="loadError = undefined" />
    <ErrorMessage :error="error" @dismiss="error = undefined" />

    <table v-if="services" class="data-table">
      <thead>
        <tr>
          <th class="narrow"></th>
          <th>Name</th>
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
          <th></th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="s in filtered" :key="s.name">
          <td><StatusIndicator :state="stateIndicator(s.active)" :tooltip="s.active" /></td>
          <td class="name">
            <RouterLink :to="serviceLink(scope, s.name)">{{ s.name }}</RouterLink>
            <span v-if="s.self" class="badge" title="The panel itself runs in this service"
              >panel</span
            >
            <div v-if="s.description && s.description !== s.name" class="muted small">
              {{ s.description }}
            </div>
          </td>
          <td
            :class="['nowrap', { failed: s.active === 'failed', muted: s.active === 'inactive' }]"
          >
            {{ stateLabel(s.active, s.sub) }}
          </td>
          <td v-if="!startup" class="muted">...</td>
          <td v-else :class="['nowrap', { muted: startup[s.name] !== 'enabled' }]">
            {{ startup[s.name] || '-' }}
          </td>
          <td>
            <div class="actions">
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
            </div>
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
.systemd {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.toolbar {
  display: flex;
  align-items: center;
  gap: 16px;
}

h2 {
  margin: 0;
}

.filters {
  margin-left: auto;
  display: flex;
  gap: 8px;
}

input[type='search'],
select {
  background-color: var(--lighter-bg-color);
  color: var(--text-color);
  border: var(--border);
  border-radius: var(--border-radius);
  padding: 4px 8px;
}

input[type='search'] {
  width: 240px;
}

.segmented {
  display: inline-flex;
}

.segmented button {
  border-radius: 0;
}

.segmented button:first-child {
  border-radius: var(--border-radius) 0 0 var(--border-radius);
}

.segmented button:last-child {
  border-radius: 0 var(--border-radius) var(--border-radius) 0;
  border-left: none;
}

.segmented button.checked {
  background-color: var(--primary-color);
  border-color: var(--primary-color);
  color: var(--on-accent-color);
}

.narrow {
  width: 24px;
}

.name {
  width: 100%;
  word-break: break-all;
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
</style>
