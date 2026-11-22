<template>
  <button
    type="button"
    class="grid-day-cell-btn"
    :class="{ 'has-hours': !!params.value }"
    @click="params.context.openLog(params.data, params.colDef.field)"
  >
    {{ params.value || '-' }}
  </button>
</template>

<script setup>
defineProps({
  params: { type: Object, required: true },
})
</script>

<!--
  Unscoped: AG Grid mounts cell-renderer components through its own
  framework bridge, which doesn't attach Vue's data-v-xxxx scope attribute,
  so a scoped <style> block here silently never matches anything. Classes
  are prefixed to avoid colliding with the rest of the app's styles.
-->
<style>
.grid-day-cell-btn {
  width: 100%;
  height: 100%;
  /* "background: none" only resets background-image (not -color) in the
     shorthand - background-color is what actually needs clearing here, to
     remove the native button's default gray chrome. */
  background-color: transparent;
  border: none;
  appearance: none;
  cursor: pointer;
  font: inherit;
  color: inherit;
}
.grid-day-cell-btn.has-hours {
  color: rgb(var(--v-theme-primary));
  font-weight: bold;
}
</style>
