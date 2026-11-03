<script setup lang="ts">
// called before the element is inserted into the DOM.
// use this to set the "enter-from" state of the element
function onBeforeEnter(el: Element) {}

// called one frame after the element is inserted.
// use this to start the entering animation.
function onEnter(el: Element, done: () => void) {
  // call the done callback to indicate transition end
  // optional if used in combination with CSS
  done()
}

// called when the enter transition has finished.
function onAfterEnter(el: Element) {}

// called when the enter transition is cancelled before completion.
function onEnterCancelled(el: Element) {}

// called before the leave hook.
// Most of the time, you should just use the leave hook
function onBeforeLeave(el: Element) {}

// called when the leave transition starts.
// use this to start the leaving animation.
function onLeave(el: Element, done: () => void) {
  // call the done callback to indicate transition end
  // optional if used in combination with CSS
  done()
}

// called when the leave transition has finished and the
// element has been removed from the DOM.
function onAfterLeave(el: Element) {}

// only available with v-show transitions
function onLeaveCancelled(el: Element) {}
</script>

<template>
  <Transition
    name="collapse"
    @before-enter="onBeforeEnter"
    @enter="onEnter"
    @after-enter="onAfterEnter"
    @enter-cancelled="onEnterCancelled"
    @before-leave="onBeforeLeave"
    @leave="onLeave"
    @after-leave="onAfterLeave"
    @leave-cancelled="onLeaveCancelled"
  >
    <slot />
  </Transition>
</template>
