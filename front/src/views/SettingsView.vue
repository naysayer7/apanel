<script setup lang="ts">
import { PhArrowsClockwise, PhCheck } from '@phosphor-icons/vue'
import { inject, onMounted, ref, type Ref } from 'vue'
import { applyUpdate, getUpdateStatus, setAutoUpdate, type UpdateStatus } from '@/api/update'
import type { HostInfoResponse } from '@/api/host-info'
import { setPassword } from '@/api/auth'
import router from '@/router'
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

const host = inject<Ref<HostInfoResponse | undefined>>('host')
const password = ref('')
const confirmation = ref('')
const { pending: saving, error: passwordError, run: save } = useAction()

async function changePassword() {
  if (password.value !== confirmation.value) return
  if (
    !password.value &&
    !confirm(
      'Anyone who can reach the panel will be able to log in with a blank password. Continue?',
    )
  ) {
    return
  }
  const saved = await save(async () => {
    await setPassword(password.value)
    return true
  })
  if (saved) router.replace('/login')
}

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
            <div class="preview" :class="option.value"><i /><b /></div>
            <div class="caption">
              {{ option.label
              }}<PhCheck v-if="theme === option.value" weight="duotone" :size="14" />
            </div>
          </label>
        </div>
      </div>
      <div class="muted">
        System follows your desktop theme. Your choice is saved in this browser.
      </div>
    </section>

    <section v-if="host && !host.temporarySession">
      <h3>Password</h3>
      <ErrorMessage :error="passwordError" @dismiss="passwordError = undefined" />
      <form @submit.prevent="changePassword">
        <label
          >New password<input v-model="password" type="password" autocomplete="new-password"
        /></label>
        <label
          >Confirm password<input
            v-model="confirmation"
            type="password"
            autocomplete="new-password"
        /></label>
        <div v-if="password !== confirmation" class="invalid">Passwords do not match.</div>
        <div class="muted">
          Leave both fields blank to allow anyone to log in. Saving signs out all sessions.
        </div>
        <button type="submit" :disabled="saving || password !== confirmation">Set password</button>
      </form>
    </section>

    <section>
      <h3>
        Updates
        <span
          v-if="status?.latest && !status.updateAvailable && !status.checkError"
          class="dot good"
          >Up to date</span
        >
      </h3>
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
          <label
            class="auto"
            :title="
              status.cannotUpdate || 'Checked every 6 hours, the panel restarts after updating'
            "
          >
            <input
              type="checkbox"
              :checked="status.autoUpdate"
              :disabled="pending || !!status.cannotUpdate"
              @change="toggleAutoUpdate"
            />
            Automatically install updates
          </label>
          <button class="secondary" :disabled="pending || restarting" @click="load(true)">
            <PhArrowsClockwise :size="16" weight="duotone" />Check for updates
          </button>
          <button
            v-if="status.updateAvailable && status.latest"
            :disabled="pending || restarting || !!status.cannotUpdate"
            :title="status.cannotUpdate"
            @click="update"
          >
            Update to {{ status.latest.version }}
          </button>
        </div>
        <div v-if="status.cannotUpdate" class="muted">{{ status.cannotUpdate }}</div>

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
.settings {
  max-width: 720px;
}
section {
  padding: 11px 11px 16px;
  border: var(--border);
  border-radius: 2px;
  background: var(--bg-color);
  margin-bottom: 10px;
}
h3 {
  margin-bottom: 14px;
}
h3 span {
  float: right;
  font-size: 12px;
  font-weight: 400;
  margin-right: 18px;
}
form {
  display: grid;
  justify-items: start;
  gap: 12px;
}
form label {
  display: grid;
  grid-template-columns: 142px minmax(0, 1fr);
  align-items: center;
  width: min(100%, 420px);
}
form input {
  min-width: 0;
}
.theme-row,
.versions {
  display: grid;
  grid-template-columns: 142px 1fr;
}
#theme-label {
  padding-top: 6px;
}
.segmented {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 10px;
  margin-right: 12px;
}
.segmented label {
  border: var(--control);
  border-radius: 2px;
  cursor: pointer;
  overflow: hidden;
}
.segmented label:focus-within {
  outline: 2px solid var(--accent-text-color);
}
input[type='radio'] {
  position: absolute;
  opacity: 0;
}
.preview {
  display: grid;
  grid-template-columns: 22% 1fr;
  padding: 7px;
  gap: 4px;
  height: 72px;
  background: var(--canvas);
}
.preview.light {
  color-scheme: light;
}
.preview.dark {
  color-scheme: dark;
}
.preview i,
.preview b {
  background: light-dark(var(--bg-color), var(--lighter-bg-color));
  padding: 6px;
}
.preview i:before,
.preview b:before {
  content: '';
  display: block;
  height: 5px;
  background: var(--primary-color);
}
.preview b:before {
  height: 3px;
  margin-top: 18px;
  background: light-dark(var(--border-color), var(--control-border));
  box-shadow:
    0 10px light-dark(var(--border-color), var(--control-border)),
    0 20px light-dark(var(--border-color), var(--control-border));
}
.caption {
  display: flex;
  justify-content: space-between;
  padding: 7px 9px;
  font-weight: 500;
}
.segmented label.checked {
  border-color: var(--accent-text-color);
  color: var(--accent-text-color);
  background: var(--hover-bg-color);
}
.theme-row + .muted {
  margin: 18px 0 0 142px;
}
.versions {
  row-gap: 13px;
  margin: 20px 0;
}
dt {
  color: var(--secondary-text-color);
}
dd {
  margin: 0;
}
.buttons {
  border-top: var(--border);
  padding: 24px 0 12px;
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}
.auto {
  margin-right: auto;
}
@media (max-width: 750px) {
  .theme-row {
    display: block;
  }
  .segmented {
    margin: 8px 0;
  }
  .theme-row + .muted {
    margin-left: 0;
  }
  .preview {
    height: 52px;
  }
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
@media (max-width: 700px) {
  section {
    padding: 14px;
  }
  h3 {
    font-size: 16px;
    margin: -1px -14px 14px;
    padding: 0 14px 13px;
    border-bottom: var(--border);
  }
  .preview b:before {
    margin-top: 5px;
    box-shadow:
      0 6px var(--border-color),
      0 12px var(--border-color);
  }
  .segmented {
    gap: 6px;
  }
  .versions {
    grid-template-columns: auto 1fr;
  }
  .versions dd {
    text-align: right;
  }
  .buttons {
    display: grid;
    gap: 16px;
  }
  form label {
    grid-template-columns: 1fr;
    gap: 5px;
  }
  form button {
    width: 100%;
  }

  .preview.dark {
    background: #10151e;
  }
  .preview.dark :is(i, b) {
    background: #202936;
  }
  .preview.dark b:before {
    background: #364357;
    box-shadow:
      0 6px #364357,
      0 12px #364357;
  }
  .preview.light {
    background: #f4f6f9;
  }
  .preview.light :is(i, b) {
    background: white;
  }
  .preview.light b:before {
    background: #dde3ec;
    box-shadow:
      0 6px #dde3ec,
      0 12px #dde3ec;
  }
}
</style>
