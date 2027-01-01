<script setup lang="ts">
import { mobile } from '@/utils/mobile'
import BottomSheet from './BottomSheet.vue'
import PropertyList, { type Property } from './PropertyList.vue'
import { useId, ref, onBeforeUnmount } from 'vue'
import { PhDotsThree } from '@phosphor-icons/vue'

const open = ref(false)
defineProps<{ label: string; detail?: string; inline?: boolean; properties?: Property[] }>()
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
  <template v-if="mobile">
    <button class="trigger" :aria-label="'Actions for ' + label" @click="open = true">
      <PhDotsThree weight="duotone" :size="22" />
    </button>
    <BottomSheet v-if="open" :title="label" @close="open = false">
      <template #info><PropertyList v-if="properties" :items="properties" /></template><slot />
    </BottomSheet>
  </template>
  <div v-else-if="inline" class="row-buttons" role="group" :aria-label="label"><slot /></div>
  <template v-else>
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
  opacity: 0;
  transform: translateY(-4px);
  transition:
    opacity var(--transition-duration) ease-in,
    transform var(--transition-duration) ease-in,
    display var(--transition-duration) allow-discrete,
    overlay var(--transition-duration) allow-discrete;
  pointer-events: none;
}
[popover]:popover-open {
  opacity: 1;
  transform: none;
  transition-timing-function: ease-out;
  pointer-events: auto;
}
@starting-style {
  [popover]:popover-open {
    opacity: 0;
    transform: translateY(-4px);
  }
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
@media (max-width: 700px) {
  .trigger {
    height: 44px;
    width: 42px;
  }
}
</style>
