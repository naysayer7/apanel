<script setup lang="ts">
import { useId, ref, onBeforeUnmount } from 'vue'
import { PhDotsThree } from '@phosphor-icons/vue'
defineProps<{ label: string; detail?: string }>()
const id = useId()
const menu = ref<HTMLElement>()
function position(event: Event) {
  const rect = (event.currentTarget as HTMLElement).getBoundingClientRect()
  const el = menu.value!
  el.style.left = Math.max(4, rect.right - 224) + 'px'
  el.style.top = rect.bottom + 'px'
  requestAnimationFrame(() => {
    if (el.isConnected && el.getBoundingClientRect().bottom > innerHeight)
      el.style.top = Math.max(4, rect.top - el.offsetHeight) + 'px'
  })
}
// A fixed popover should not drift away from its row when the list scrolls.
let controller: AbortController | undefined
onBeforeUnmount(() => controller?.abort())
function onToggle(event: Event) {
  const el = event.target as HTMLElement
  if (el.matches(':popover-open')) {
    controller = new AbortController()
    const signal = controller.signal
    el.addEventListener('beforetoggle', () => controller?.abort(), { once: true })
    document.addEventListener('scroll', () => el.hidePopover(), {
      capture: true,
      signal,
      once: true,
    })
    window.addEventListener('resize', () => el.hidePopover(), { signal, once: true })
  }
}
</script>
<template>
  <button
    class="trigger"
    :popovertarget="id"
    :aria-label="'Actions for ' + label"
    @click="position"
  >
    <PhDotsThree weight="bold" :size="18" />
  </button>
  <div ref="menu" :id="id" popover @toggle="onToggle" @click="menu?.hidePopover()">
    <header>
      {{ label }}<small v-if="detail" class="mono muted">{{ detail }}</small>
    </header>
    <slot />
  </div>
</template>
<style scoped>
.trigger {
  vertical-align: middle;
  background: transparent;
  color: var(--secondary-text-color);
  height: 24px;
  width: 32px;
  padding: 0;
}
.trigger:hover:enabled,
.trigger:has(+ :popover-open) {
  background: var(--border-color);
}
[popover] {
  position: fixed;
  inset: auto;
  margin: 0;
  padding: 0;
  width: 224px;
  background: var(--bg-color);
  border: var(--control);
  color: var(--text-color);
  border-radius: 2px;
}
header {
  padding: 7px 9px;
  border-bottom: var(--border);
  font-weight: 600;
  white-space: nowrap;
  text-overflow: ellipsis;
  overflow: hidden;
}
small {
  display: block;
  font-size: 11px;
  font-weight: 400;
}
[popover] :deep(:is(button, a)) {
  display: flex;
  justify-content: space-between;
  align-items: center;
  width: 100%;
  height: 28px;
  padding: 0 9px;
  font: inherit;
  background: transparent;
  border: none;
  color: inherit;
}
[popover] :deep(.danger) {
  color: var(--danger-color);
}
[popover] :deep(:is(button:enabled, a):hover) {
  background: var(--hover-bg-color);
}
</style>
