<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { applyUpdate, getUpdateStatus, setAutoUpdate, type UpdateStatus } from '@/api/update'
import { useAction } from '@/utils/hooks'
import { setTheme, theme, type Theme } from '@/utils/theme'
import { formatDate, formatRelativeTime } from '@/utils/time'
import ErrorMessage from '@/components/ErrorMessage.vue'
import LoaderBlock from '@/components/LoaderBlock.vue'

const RESTART_POLL_INTERVAL = 1000

const THEMES: { value: Theme; label: string }[] = [
  { value: 'system', label: 'System' },
  { value: 'light', label: 'Light' },
  { value: 'dark', label: 'Dark' },
]

const status = ref<UpdateStatus>()
const restarting = ref(false)
const { pending, error, run } = useAction()

async function load(check = false) {
  const result = await run(() => getUpdateStatus(check))
  if (result) status.value = result
}

onMounted(() => load())

async function update() {
  const latest = status.value?.latest
  if (!latest) return
  if (
    !confirm(`Update to ${latest.version}? The panel restarts and you will need to log in again.`)
  ) {
    return
  }
  const result = await run(async () => {
    await applyUpdate()
    return true
  })
  if (!result) return

  // Sessions are kept in memory, so once the new version answers, requests get 401
  // and the client opens the login form, coming back here afterwards
  restarting.value = true
  const poll = async () => {
    try {
      status.value = await getUpdateStatus()
      restarting.value = false
    } catch {
      setTimeout(poll, RESTART_POLL_INTERVAL)
    }
  }
  setTimeout(poll, RESTART_POLL_INTERVAL)
}

async function toggleAutoUpdate(event: Event) {
  const enabled = (event.target as HTMLInputElement).checked
  const result = await run(async () => {
    await setAutoUpdate(enabled)
    return true
  })
  if (status.value) status.value.autoUpdate = result ? enabled : !enabled
}
</script>

<template>
  <div class="settings">
    <h2>Settings</h2>

    <section>
      <h3>Appearance</h3>
      <div class="theme-row">
        <span id="theme-label">Theme</span>
        <div class="segmented" role="radiogroup" aria-labelledby="theme-label">
          <label
            v-for="option in THEMES"
            :key="option.value"
            :class="{ checked: theme === option.value }"
          >
            <input
              type="radio"
              name="theme"
              :value="option.value"
              :checked="theme === option.value"
              @change="setTheme(option.value)"
            />
            {{ option.label }}
          </label>
        </div>
      </div>
      <div class="muted">
        System follows the light or dark setting of your browser or desktop. The choice is saved in
        this browser.
      </div>
    </section>

    <section>
      <h3>Updates</h3>
      <ErrorMessage :error="error" @dismiss="error = undefined" />

      <div v-if="restarting" class="notice">Installed, waiting for the panel to restart...</div>

      <template v-if="status">
        <dl class="versions">
          <dt>Installed</dt>
          <dd class="mono">{{ status.current }}</dd>
          <dt>Latest</dt>
          <dd>
            <template v-if="status.latest">
              <a :href="status.latest.url" target="_blank" class="mono">{{
                status.latest.version
              }}</a>
              <span class="muted" :title="formatDate(status.latest.publishedAt)">
                · released {{ formatRelativeTime(status.latest.publishedAt) }}
              </span>
            </template>
            <span v-else class="muted">Unknown</span>
          </dd>
          <dt>Checked</dt>
          <dd>
            <span v-if="status.checkedAt" class="muted" :title="formatDate(status.checkedAt)">
              {{ formatRelativeTime(status.checkedAt) }}
            </span>
            <span v-if="status.checkError" class="invalid"> · {{ status.checkError }}</span>
          </dd>
        </dl>

        <div class="buttons">
          <button class="secondary" :disabled="pending || restarting" @click="load(true)">
            Check now
          </button>
          <button
            v-if="status.updateAvailable && status.latest"
            :disabled="pending || restarting || !!status.cannotUpdate"
            :title="status.cannotUpdate"
            @click="update"
          >
            Update to {{ status.latest.version }}
          </button>
          <span v-else-if="status.latest" class="muted">Up to date</span>
        </div>
        <div v-if="status.cannotUpdate" class="muted">{{ status.cannotUpdate }}</div>

        <label class="auto" :title="status.cannotUpdate">
          <input
            type="checkbox"
            :checked="status.autoUpdate"
            :disabled="pending || !!status.cannotUpdate"
            @change="toggleAutoUpdate"
          />
          Install updates automatically
          <span class="muted">(checked every 6 hours, the panel restarts after updating)</span>
        </label>

        <details v-if="status.latest?.notes && status.updateAvailable" open>
          <summary>What's new in {{ status.latest.version }}</summary>
          <pre class="notes">{{ status.latest.notes }}</pre>
        </details>
      </template>
      <LoaderBlock v-else-if="!error" />
    </section>
  </div>
</template>

<style scoped>
.theme-row {
  display: flex;
  align-items: center;
  gap: 16px;
}

.segmented {
  display: inline-flex;
  border: var(--border);
  border-radius: var(--border-radius);
  overflow: hidden;
}

.segmented label {
  padding: 4px 14px;
  cursor: pointer;
  user-select: none;
}

.segmented label + label {
  border-left: var(--border);
}

.segmented label:hover {
  background-color: var(--hover-bg-color);
}

.segmented label.checked {
  background-color: var(--primary-color);
  color: var(--on-accent-color);
}

/* Hidden but focusable, the label shows the state */
.segmented input {
  position: absolute;
  opacity: 0;
  pointer-events: none;
}

.segmented label:has(input:focus-visible) {
  outline: 2px solid var(--accent-text-color);
  outline-offset: -2px;
}

.settings {
  display: flex;
  flex-direction: column;
  gap: 16px;
  max-width: 800px;
}

h2,
h3 {
  margin: 0;
}

section {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.versions {
  display: grid;
  grid-template-columns: max-content 1fr;
  gap: 6px 24px;
  margin: 0;
}

dt {
  color: var(--secondary-text-color);
}

dd {
  margin: 0;
}

.mono {
  font-family: var(--monospace-font);
}

.buttons {
  display: flex;
  align-items: center;
  gap: 8px;
}

.auto {
  display: flex;
  align-items: center;
  gap: 6px;
}

/* Same look as ErrorMessage, in the info color */
.notice {
  padding: 8px 12px;
  border: var(--border-size) solid var(--info-color);
  border-radius: var(--border-radius);
}

.notes {
  white-space: pre-wrap;
  font-family: var(--monospace-font);
  background-color: var(--lighter-bg-color);
  border: var(--border);
  border-radius: var(--border-radius);
  padding: 12px;
}

summary {
  cursor: pointer;
}

.muted {
  color: var(--secondary-text-color);
}

.invalid {
  color: var(--danger-color);
}
</style>
