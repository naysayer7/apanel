<script setup lang="ts">
import { PhArrowLeft, PhCaretRight } from '@phosphor-icons/vue'
import { mobile } from '@/utils/mobile'
import DetailTabs from '@/components/DetailTabs.vue'
import { capitalize, computed, ref } from 'vue'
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

const logs = ref(false)
const expanded = ref<'dependencies' | 'file'>()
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
    <RouterLink
      v-if="mobile"
      class="back"
      :to="{ path: '/systemd', query: scope === 'user' ? { scope } : {} }"
    >
      <PhArrowLeft :size="18" /> Services
    </RouterLink>
    <div class="header">
      <div>
        <h2>{{ name }}</h2>
        <div class="muted">
          <span v-if="scope === 'user'">User service · </span>{{ details?.description }}
        </div>
      </div>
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
      <div v-if="details.self" class="notice">
        The panel itself runs in this service: stopping it stops the panel.
      </div>
      <DetailTabs v-if="mobile" v-model="logs" aria-label="Service" />
      <template v-if="!mobile || !logs">
        <dl class="overview card">
          <div class="state">
            <dt v-if="!mobile">State</dt>
            <dd>
              <span
                :class="{ failed: details.active === 'failed', good: details.active === 'active' }"
                ><StatusIndicator :state="stateIndicator(details.active)" />{{
                  capitalize(stateLabel(details.active, details.sub))
                }}</span
              >
              <span v-if="since" class="muted" :title="formatDate(since)"
                >Since {{ formatRelativeTime(since) }}</span
              >
            </dd>
          </div>
          <div v-if="details.mainPid">
            <dt>Main PID</dt>
            <dd>
              <RouterLink :to="{ path: '/processes', query: { search: String(details.mainPid) } }">
                {{ details.mainPid }}
              </RouterLink>
            </dd>
          </div>
          <div v-if="details.memory !== undefined">
            <dt>Memory</dt>
            <dd>{{ formatBytes(details.memory) }}</dd>
          </div>
          <div v-if="details.cpuNanos !== undefined">
            <dt title="CPU time used since it started">CPU time</dt>
            <dd>{{ formatDuration(details.cpuNanos / 1e9) }}</dd>
          </div>
          <div v-if="details.tasks !== undefined">
            <dt title="Processes and threads">Tasks</dt>
            <dd>{{ details.tasks }}</dd>
          </div>
        </dl>
        <div class="panels-grid">
          <section class="card">
            <h4>Configuration</h4>
            <dl class="properties">
              <template
                v-if="
                  details.active === 'failed' || (details.result && details.result !== 'success')
                "
              >
                <dt>Last result</dt>
                <dd class="failed">
                  {{ details.result
                  }}<template v-if="details.exitStatus">
                    (exit status {{ details.exitStatus }})</template
                  >
                </dd>
              </template>
              <template v-if="details.restart && details.restart !== 'no'">
                <dt title="When systemd restarts it after it exits">Restart policy</dt>
                <dd>
                  {{ details.restart }}<span class="muted"> · {{ details.restarts }} restarts</span>
                </dd>
              </template>
              <dt
                title="enabled: starts at boot or when needed. disabled: only when started by hand or by another unit. static: started by other units"
              >
                Startup
              </dt>
              <dd>
                {{ details.unitFileState || '-' }}
                <span v-if="details.preset" class="muted"> · preset: {{ details.preset }}</span>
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
            </dl>
          </section>
          <section
            class="card files"
            v-if="
              details.fragmentPath ||
              details.dropInPaths.length ||
              details.documentation.length ||
              dependencies.length ||
              details.file
            "
          >
            <h4>Unit files</h4>
            <dl
              v-if="
                details.fragmentPath || details.dropInPaths.length || details.documentation.length
              "
              class="properties"
            >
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
                    <a
                      v-if="isWebLink(doc)"
                      :href="doc"
                      target="_blank"
                      rel="noopener noreferrer"
                      >{{ doc }}</a
                    >
                    <span v-else class="mono">{{ doc }}</span>
                  </div>
                </dd>
              </template>
            </dl>
            <div class="disclosures">
              <button
                v-if="dependencies.length"
                :aria-expanded="expanded === 'dependencies'"
                @click="expanded = expanded === 'dependencies' ? undefined : 'dependencies'"
              >
                <PhCaretRight />Dependencies
              </button>
              <button
                v-if="details.file"
                :aria-expanded="expanded === 'file'"
                @click="expanded = expanded === 'file' ? undefined : 'file'"
              >
                <PhCaretRight />Unit file
              </button>
            </div>
          </section>
        </div>
        <section v-if="expanded === 'dependencies'" class="card">
          <h4>Dependencies</h4>
          <dl class="properties">
            <template v-for="[label, units, hint] in dependencies" :key="label">
              <dt :title="hint">{{ label }}</dt>
              <dd class="mono">{{ units.join(' ') }}</dd>
            </template>
          </dl>
        </section>
        <section v-if="expanded === 'file'" class="card">
          <h4>Unit file</h4>
          <pre>{{ details.file }}</pre>
        </section>
      </template>
      <ServiceLogs v-if="!mobile || logs" :scope="scope" :name="name" />
    </template>
    <LoaderBlock v-else-if="!loadError" />
  </div>
</template>
<style scoped>
.service {
  display: flex;
  flex-direction: column;
  gap: 10px;
  min-height: 100%;
  overflow-wrap: anywhere;
  line-height: 18px;
}
.header,
.actions,
.back,
.state dd {
  display: flex;
  align-items: center;
  gap: 8px;
}
.header {
  justify-content: space-between;
  flex-wrap: wrap;
  min-height: 48px;
}
h2 {
  font-size: 20px;
  line-height: 26px;
  margin-bottom: 4px;
}
.actions {
  flex-wrap: wrap;
}
.actions button {
  min-width: 62px;
  white-space: nowrap;
}
.card,
.notice {
  background: var(--bg-color);
  border: var(--border);
  border-radius: var(--border-radius);
  min-width: 0;
}
.notice {
  padding: 8px 12px;
  border-color: var(--info-color);
}
.failed {
  color: var(--danger-color);
}
dl,
dd,
pre {
  margin: 0;
}
.overview {
  display: flex;
  padding-block: 12px;
}
.overview > div {
  flex: 1;
  padding-inline: 14px;
}
.overview > div + div {
  border-left: var(--border);
}
.overview .state {
  flex: 1.75;
}
.state dd {
  flex-wrap: wrap;
  gap: 4px 14px;
}
.state .muted {
  font:
    12px/18px 'Inter Variable',
    sans-serif;
}
.overview dd {
  margin-top: 5px;
  font: 15px/20px var(--monospace-font);
}
.state dd {
  font:
    500 14px/20px 'Inter Variable',
    sans-serif;
}
.panels-grid {
  display: grid;
  grid-template-columns: minmax(0, 38fr) minmax(0, 62fr);
  gap: 10px;
}
h4 {
  padding: 8px 12px;
  border-bottom: var(--border);
}
.properties {
  display: grid;
  grid-template-columns: minmax(108px, 30%) minmax(0, 1fr);
  gap: 10px 12px;
  padding: 8px 12px;
}
.files {
  display: flex;
  flex-direction: column;
}
.files .properties {
  grid-template-columns: 94px minmax(0, 1fr);
}
dt {
  color: var(--secondary-text-color);
}
dt[title] {
  cursor: help;
}
.properties dd:not(.mono) {
  font-weight: 500;
}
.disclosures {
  display: flex;
  margin-top: auto;
}
.disclosures button {
  flex: 1;
  justify-content: flex-start;
  background: var(--lighter-bg-color);
  border: none;
  border-top: var(--border);
  color: inherit;
  height: 44px;
  padding: 0 12px;
}
.disclosures button + button {
  border-left: var(--border);
}
.disclosures button:hover,
.disclosures button[aria-expanded='true'] {
  background: var(--hover-bg-color);
  color: var(--accent-text-color);
}
.disclosures svg {
  transition: transform var(--transition-duration);
  color: var(--secondary-text-color);
}
.disclosures [aria-expanded='true'] svg {
  transform: rotate(90deg);
}
pre {
  padding: 12px;
  overflow: auto;
  max-height: 40dvh;
}
@media (max-width: 1000px) {
  .panels-grid {
    grid-template-columns: minmax(0, 1fr);
  }
}
@media (max-width: 700px) {
  .service {
    gap: 12px;
    min-height: 0;
  }
  .back {
    height: 42px;
    margin-bottom: -12px;
    font-size: 13px;
  }
  .header {
    gap: 14px;
    font-size: 13px;
  }
  .actions {
    width: 100%;
  }
  .actions button {
    flex: 1;
    padding-inline: 5px;
  }
  .actions:has(:nth-child(4)) button {
    flex-basis: 40%;
  }
  .tab-strip {
    margin-top: -4px;
  }
  .overview {
    flex-wrap: wrap;
    row-gap: 12px;
    padding-top: 0;
  }
  .overview .state {
    flex-basis: 100%;
    border-bottom: var(--border);
    padding-block: 10px;
  }
  .overview > div {
    padding-inline: clamp(5px, 2.7vw, 12px);
  }
  .overview:has(.state:only-child) {
    padding-bottom: 0;
  }
  .overview .state:only-child {
    border-bottom: 0;
  }
  .overview .state + div {
    border: 0;
  }
  .overview dd {
    font-size: 13px;
  }
  .state dd {
    margin: 0;
    justify-content: space-between;
    font-weight: 400;
  }
  h4 {
    display: none;
  }
  .properties {
    display: block;
    padding: 0 12px;
  }
  .properties dt {
    float: left;
    margin-right: 12px;
    clear: left;
    padding: 8px 0;
  }
  .properties dd {
    text-align: right;
    padding: 8px 0;
  }
  .properties dd:not(:last-child) {
    border-bottom: var(--border);
  }
  .files {
    border: 0;
    background: transparent;
    gap: 12px;
  }
  .files .properties,
  .disclosures {
    border: var(--border);
    background: var(--bg-color);
    border-radius: var(--border-radius);
  }
  .properties dd {
    min-height: 34px;
  }
  .files .properties dt {
    float: none;
    padding-bottom: 0;
  }
  .files .properties dd {
    text-align: left;
    padding-top: 3px;
  }
  .disclosures {
    flex-direction: column;
  }
  .disclosures button {
    flex: none;
    flex-direction: row-reverse;
    justify-content: space-between;
    background: var(--bg-color);
  }
  .disclosures button:first-child {
    border-top: none;
  }
  .disclosures button + button {
    border-left: 0;
  }
}
</style>
