<script setup lang="ts">
import { mobile } from '@/utils/mobile'
import { ref } from 'vue'
import { PhArrowsClockwise } from '@phosphor-icons/vue'
import InterfacesTable from '@/components/network/InterfacesTable.vue'
import SocketsTable from '@/components/network/SocketsTable.vue'

const sockets = ref(false)
const interfacesTable = ref<InstanceType<typeof InterfacesTable>>()
const socketsTable = ref<InstanceType<typeof SocketsTable>>()
</script>

<template>
  <div class="network">
    <template v-if="mobile"
      ><button
        aria-label="Refresh"
        class="secondary refresh"
        @click="(sockets ? socketsTable : interfacesTable)?.refresh()"
      >
        <PhArrowsClockwise weight="duotone" />
      </button>
      <nav class="tab-strip" :style="{ '--active': Number(sockets) }">
        <button
          v-for="name in ['Interfaces', 'Sockets']"
          :key="name"
          :aria-pressed="sockets === (name === 'Sockets')"
          @click="sockets = name === 'Sockets'"
        >
          {{ name }}
        </button>
      </nav></template
    >
    <div class="panels">
      <Transition name="fade">
        <InterfacesTable ref="interfacesTable" v-show="!mobile || !sockets" />
      </Transition>
      <Transition name="fade">
        <SocketsTable ref="socketsTable" v-show="!mobile || sockets" />
      </Transition>
    </div>
  </div>
</template>

<style scoped>
.network,
.panels {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

h2 {
  margin: 0;
}
@media (max-width: 700px) {
  nav {
    margin-top: -8px;
  }
  nav button {
    background: none;
    color: var(--secondary-text-color);
    border: none;
    height: 42px;
  }
  nav button[aria-pressed='true'] {
    color: var(--accent-text-color);
    font-weight: 600;
  }

  nav button:hover:enabled {
    background: var(--hover-bg-color);
  }
}
</style>
