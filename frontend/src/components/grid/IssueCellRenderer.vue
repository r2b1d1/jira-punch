<template>
  <div class="d-flex align-center fill-height">
    <v-chip
      size="x-small"
      :color="params.data.resolved ? 'green' : 'blue'"
      class="mr-2"
      label
      link
      @click="params.context.openIssue(params.data.issueKey)"
    >{{ params.data.issueKey }}</v-chip>
    <span class="grid-summary-text text-truncate" :title="params.data.summary">{{ params.data.summary }}</span>
  </div>
</template>

<script setup>
defineProps({
  params: { type: Object, required: true },
})
</script>

<!-- Unscoped: see the comment in DayCellRenderer.vue - scoped styles never
     match here since AG Grid mounts this outside Vue's normal scoping. -->
<style>
.grid-summary-text {
  min-width: 0;
}
</style>
