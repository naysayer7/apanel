<script setup lang="ts">
import { onMounted, ref } from 'vue'
defineProps<{ title: string }>()
const emit = defineEmits<{ close: [] }>()
const dialog = ref<HTMLDialogElement>()
onMounted(() => dialog.value?.showModal())

// Keep the dialog mounted until its native close transition finishes, including Escape.
async function onClose() {
  const animations = dialog.value?.getAnimations() ?? []
  await Promise.allSettled(animations.map((animation) => animation.finished))
  emit('close')
}
</script>
<template>
  <Teleport to="body">
    <dialog ref="dialog" :aria-label="title" @close="onClose" @click.self="dialog?.close()">
      <section>
        <header>
          <h2>{{ title }}</h2>
          <button autofocus @click="dialog?.close()">Close</button>
        </header>
        <slot name="info" />
        <div class="items" @click="dialog?.close()"><slot /></div>
      </section>
    </dialog>
  </Teleport>
</template>
<style scoped>
dialog {
  margin: auto 0 0;
  width: 100%;
  max-width: none;
  max-height: 90dvh;
  padding: 0;
  border: 0;
  color: var(--text-color);
  background: var(--bg-color);
  overscroll-behavior: contain;
  transform: translateY(100%);
  transition:
    transform var(--transition-duration) ease-in,
    display var(--transition-duration) allow-discrete,
    overlay var(--transition-duration) allow-discrete;
  pointer-events: none;
}
dialog[open] {
  transform: translateY(0);
  transition-timing-function: ease-out;
  pointer-events: auto;
}
dialog::backdrop {
  background: #17233957;
  opacity: 0;
  transition:
    opacity var(--transition-duration),
    display var(--transition-duration) allow-discrete,
    overlay var(--transition-duration) allow-discrete;
}
dialog[open]::backdrop {
  opacity: 1;
}
@starting-style {
  dialog[open] {
    transform: translateY(100%);
  }
  dialog[open]::backdrop {
    opacity: 0;
  }
}
section {
  padding: 8px 0 calc(10px + env(safe-area-inset-bottom));
}
section:before {
  content: '';
  display: block;
  margin: auto;
  width: 40px;
  height: 4px;
  background: var(--control-border);
  border-radius: 2px;
}
header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding-left: 16px;
  border-bottom: var(--border);
}
h2 {
  font-size: 17px;
  overflow-wrap: anywhere;
}
header button {
  background: none;
  color: var(--accent-text-color);
  height: 48px;
  font-size: 13px;
}
.items :deep(:is(button, a)) {
  width: 100%;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 16px;
  min-height: 54px;
  background: none;
  border: none;
  border-bottom: var(--border);
  color: inherit;
  font-size: 14px;
  font-weight: 500;
  text-decoration: none;
}
.items :deep(.danger) {
  color: var(--danger-color);
}
.items :deep(.download) {
  background: var(--primary-color);
  color: white;
  justify-content: center;
  min-height: 44px;
  width: auto;
  margin: 12px 16px;
}
.items :deep(:is(button, a):active) {
  background: var(--hover-bg-color);
}
section :deep(dl) {
  padding: 16px;
  gap: 12px;
  font-size: 13px;
  border-bottom: var(--border);
  text-align: right;
}
section :deep(dt) {
  text-align: left;
}
@media (max-width: 700px) {
  .items :deep(a.destination) {
    justify-content: flex-start;
    gap: 12px;
  }
  header button:hover:enabled {
    background: var(--hover-bg-color);
  }
}
</style>
