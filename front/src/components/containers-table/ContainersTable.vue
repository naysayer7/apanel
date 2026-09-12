<script setup lang="ts">
import type { DockerContainerSummary } from '@/api/docker'
import TableRow from './TableRow.vue'

defineProps<{
  dockerSummaries: DockerContainerSummary[] | undefined
}>()
</script>

<template>
  <table>
    <thead>
      <tr>
        <th><!-- state indicator --></th>
        <th>Container</th>
        <th><!-- buttons --></th>
      </tr>
    </thead>
    <tbody>
      <TableRow v-for="summary in dockerSummaries" :key="summary.id" :summary="summary" />
    </tbody>
  </table>
</template>
