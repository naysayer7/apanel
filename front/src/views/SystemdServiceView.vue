<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute } from 'vue-router'
import {
  getService,
  serviceAction,
  type Scope,
  type ServiceAction,
  type ServiceDetails,
} from '@/api/systemd'
import type { ApiErrorResponse } from '@/api/client'
import { useAction, useInterval } from '@/utils/hooks'
import { formatBytes } from '@/utils/string'
import { formatDate, formatDuration, formatRelativeTime } from '@/utils/time'
import { stateIndicator, stateLabel } from '@/utils/systemd'
import ErrorMessage from '@/components/ErrorMessage.vue'
import LoaderBlock from '@/components/LoaderBlock.vue'
import StatusIndicator from '@/components/StatusIndicator.vue'
import ServiceLogs from '@/components/systemd/ServiceLogs.vue'

const route = useRoute()
const scope = (route.params.scope === 'user' ? 'user' : 'system') as Scope
const name = route.params.name as string

const details = ref<ServiceDetails>()
const loadError = ref<ApiErrorResponse>()
const { pending, error, run } = useAction()

async function load() {
  try {
    details.value = await getService(scope, name)
    loadError.value = undefined
  } catch (e) {
    loadError.value = e as ApiErrorResponse
  }
}

useInterval(load, 5000, true)

const running = computed(() =>
  ['active', 'activating', 'reloading'].includes(details.value?.active ?? ''),
)
const enabled = computed(() => details.value?.unitFileState === 'enabled')
/** Only services with an [Install] section can be enabled or disabled */
const canToggleStartup = computed(() =>
  ['enabled', 'disabled'].includes(details.value?.unitFileState ?? ''),
)

const since = computed(() => {
  const d = details.value
  if (!d) return 0
  return running.value ? d.activeSince : d.inactiveSince || d.stateChanged
})

const dependencies = computed(() => {
  const d = details.value
  if (!d) return []
  return (
    [
      ['Requires', d.requires, 'Units it needs: if they fail to start, this one does not start'],
      ['Wants', d.wants, 'Units started along with it, it works without them'],
      ['After', d.after, 'Units it starts after, when both are started'],
      ['Before', d.before, 'Units it starts before, when both are started'],
      ['Wanted by', d.wantedBy, 'Units that start it'],
      ['Required by', d.requiredBy, 'Units that need it'],
      ['Triggered by', d.triggeredBy, 'Timers, sockets or paths that start it'],
    ] as [string, string[], string][]
  ).filter(([, units]) => units.length > 0)
})

function isWebLink(doc: string) {
  return doc.startsWith('https://') || doc.startsWith('http://')
}

async function act(action: ServiceAction) {
  const d = details.value
  if (!d) return
  if (action === 'stop' || action === 'restart') {
    const warning = d.self
      ? `\n\nThis is the panel's own service: ${action === 'stop' ? 'the panel will stop and this page stop working' : 'the panel will restart'}.`
      : ''
    if (!confirm(`${action === 'stop' ? 'Stop' : 'Restart'} ${d.name}?${warning}`)) return
  }
  if (action === 'disable' && !confirm(`Disable ${d.name}? It won't start at boot anymore.`)) return
  await run(() => serviceAction(scope, name, action))
  load()
}
</script>

<template>
  <div class="service">
    <div class="header">
      <RouterLink :to="{ path: '/systemd', query: scope === 'user' ? { scope } : {} }">
        &larr; Services
      </RouterLink>
      <h2>{{ name }}</h2>
      <span v-if="scope === 'user'" class="muted">user service</span>
      <div v-if="details" class="actions">
        <button v-if="running" :disabled="pending" @click="act('stop')">Stop</button>
        <button v-else :disabled="pending || details.load === 'masked'" @click="act('start')">
          Start
        </button>
        <button
          class="secondary"
          :disabled="pending || details.load === 'masked'"
          @click="act('restart')"
        >
          Restart
        </button>
        <button
          v-if="details.canReload"
          class="secondary"
          :disabled="pending || !running"
          title="Ask the service to reload its configuration without restarting"
          @click="act('reload')"
        >
          Reload
        </button>
        <button
          v-if="canToggleStartup"
          class="secondary"
          :disabled="pending"
          :title="
            enabled
              ? 'Don\'t start it at boot anymore'
              : 'Start it at boot (or when its target is reached)'
          "
          @click="act(enabled ? 'disable' : 'enable')"
        >
          {{ enabled ? 'Disable' : 'Enable' }}
        </button>
      </div>
    </div>

    <ErrorMessage :error="loadError" @dismiss="loadError = undefined" />
    <ErrorMessage :error="error" @dismiss="error = undefined" />

    <template v-if="details">
      <div v-if="details.description" class="description">{{ details.description }}</div>
      <div v-if="details.self" class="notice">
        The panel itself runs in this service: stopping it stops the panel.
      </div>

      <dl class="properties">
        <dt>State</dt>
        <dd class="state">
          <StatusIndicator :state="stateIndicator(details.active)" />
          <span :class="{ failed: details.active === 'failed' }">
            {{ stateLabel(details.active, details.sub) }}
          </span>
          <span v-if="since" class="muted" :title="formatDate(since)">
            since {{ formatRelativeTime(since) }}
          </span>
        </dd>
        <template
          v-if="details.active === 'failed' || (details.result && details.result !== 'success')"
        >
          <dt>Last result</dt>
          <dd class="failed">
            {{ details.result
            }}<template v-if="details.exitStatus"> (exit status {{ details.exitStatus }})</template>
          </dd>
        </template>
        <template v-if="details.mainPid">
          <dt>Main PID</dt>
          <dd>
            <RouterLink :to="{ path: '/processes', query: { search: String(details.mainPid) } }">
              {{ details.mainPid }}
            </RouterLink>
          </dd>
        </template>
        <template v-if="details.memory !== undefined">
          <dt>Memory</dt>
          <dd>{{ formatBytes(details.memory) }}</dd>
        </template>
        <template v-if="details.cpuNanos !== undefined">
          <dt title="CPU time used since it started">CPU time</dt>
          <dd>{{ formatDuration(details.cpuNanos / 1e9) }}</dd>
        </template>
        <template v-if="details.tasks !== undefined">
          <dt title="Processes and threads">Tasks</dt>
          <dd>{{ details.tasks }}</dd>
        </template>
        <template v-if="details.restart && details.restart !== 'no'">
          <dt title="When systemd restarts it after it exits">Restart policy</dt>
          <dd>
            {{ details.restart
            }}<span class="muted"> · restarted {{ details.restarts }} times</span>
          </dd>
        </template>
        <dt
          title="enabled: starts at boot or when needed. disabled: only when started by hand or by another unit. static: started by other units"
        >
          Startup
        </dt>
        <dd>
          {{ details.unitFileState || '-' }}
          <span v-if="details.preset" class="muted">(vendor preset: {{ details.preset }})</span>
        </dd>
        <template v-if="details.type">
          <dt>Type</dt>
          <dd>{{ details.type }}</dd>
        </template>
        <template v-if="details.user || details.group">
          <dt>Runs as</dt>
          <dd>
            {{ details.user || 'root'
            }}<span v-if="details.group" class="muted">:{{ details.group }}</span>
          </dd>
        </template>
        <template v-if="details.fragmentPath">
          <dt>Unit file</dt>
          <dd class="mono">{{ details.fragmentPath }}</dd>
        </template>
        <template v-if="details.dropInPaths.length">
          <dt title="Files changing the unit file's settings">Drop-ins</dt>
          <dd class="mono">
            <div v-for="path in details.dropInPaths" :key="path">{{ path }}</div>
          </dd>
        </template>
        <template v-if="details.documentation.length">
          <dt>Documentation</dt>
          <dd>
            <div v-for="doc in details.documentation" :key="doc">
              <a v-if="isWebLink(doc)" :href="doc" target="_blank" rel="noopener noreferrer">{{
                doc
              }}</a>
              <span v-else class="mono">{{ doc }}</span>
            </div>
          </dd>
        </template>
      </dl>

      <details v-if="dependencies.length" class="block">
        <summary>Dependencies</summary>
        <dl class="properties">
          <template v-for="[label, units, hint] in dependencies" :key="label">
            <dt :title="hint">{{ label }}</dt>
            <dd class="mono">{{ units.join(' ') }}</dd>
          </template>
        </dl>
      </details>

      <details v-if="details.file" class="block">
        <summary>Unit file</summary>
        <pre class="file">{{ details.file }}</pre>
      </details>

      <ServiceLogs :scope="scope" :name="name" />
    </template>
    <LoaderBlock v-else-if="!loadError" />
  </div>
</template>

<style scoped>
.service {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.header {
  display: flex;
  align-items: center;
  gap: 16px;
}

h2 {
  margin: 0;
  word-break: break-all;
}

.actions {
  margin-left: auto;
  display: flex;
  gap: 8px;
}

.description {
  color: var(--secondary-text-color);
  margin-top: -8px;
}

.notice {
  padding: 8px 12px;
  border: var(--border-size) solid var(--info-color);
  border-radius: var(--border-radius);
}

.properties {
  display: grid;
  grid-template-columns: max-content 1fr;
  gap: 6px 24px;
  margin: 0;
}

dt {
  color: var(--secondary-text-color);
}

dt[title] {
  cursor: help;
  text-decoration: underline dotted;
  text-underline-offset: 3px;
  width: fit-content;
}

dd {
  margin: 0;
  word-break: break-word;
}

.state {
  display: flex;
  align-items: center;
  gap: 8px;
}

.block summary {
  cursor: pointer;
  font-weight: bold;
  margin-bottom: 8px;
}

.file {
  margin: 0;
  padding: 12px;
  overflow-x: auto;
  background-color: var(--lighter-bg-color);
  border: var(--border);
  border-radius: var(--border-radius);
  font-family: var(--monospace-font);
  font-size: 0.85em;
}

.mono {
  font-family: var(--monospace-font);
  font-size: 0.9em;
}

.failed {
  color: var(--danger-color);
}

.muted {
  color: var(--secondary-text-color);
}
</style>
