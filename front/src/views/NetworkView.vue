<script setup lang="ts">
import InterfacesTable from '@/components/network/InterfacesTable.vue'
import SocketsTable from '@/components/network/SocketsTable.vue'
</script>

<template>
  <div class="network">
    <InterfacesTable />
    <SocketsTable />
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
</style>
