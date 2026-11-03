<script setup lang="ts">
import InterfacesTable from '@/components/network/InterfacesTable.vue'
import SocketsTable from '@/components/network/SocketsTable.vue'
</script>

<template>
  <div class="network">
    <h2>Network</h2>
    <InterfacesTable />
    <SocketsTable />
  </div>
</template>

<style scoped>
.network {
  display: flex;
  flex-direction: column;
  gap: 24px;
}

h2 {
  margin: 0;
}
</style>
