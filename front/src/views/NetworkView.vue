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
      <nav>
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
    <InterfacesTable ref="interfacesTable" v-show="!mobile || !sockets" />
    <SocketsTable ref="socketsTable" v-show="!mobile || sockets" />
  </div>
</template>

<style scoped>
.network {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

h2 {
  margin: 0;
}
@media (max-width: 700px) {
  nav {
    display: flex;
    margin-top: -8px;
  }
  nav button {
    flex: 1;
    background: none;
    color: var(--secondary-text-color);
    border: none;
    border-bottom: var(--border);
    height: 42px;
  }
  nav button[aria-pressed='true'] {
    color: var(--accent-text-color);
    border-bottom: 2px solid;
    font-weight: 600;
  }

  nav button:hover:enabled {
    background: var(--hover-bg-color);
  }
}
</style>
