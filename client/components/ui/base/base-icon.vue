<script lang="ts" setup>
import type { BaseIconPath } from './icons';

defineProps<{ icon: readonly BaseIconPath[] }>();
</script>

<template>
  <svg class="base-icon" width="14" height="14" viewBox="0 0 14 14" fill="none" aria-hidden="true">
    <path
      v-for="(path, i) in icon"
      :key="i"
      :d="path.d"
      :fill-rule="path.evenodd ? 'evenodd' : undefined"
      :clip-rule="path.evenodd ? 'evenodd' : undefined"
      fill="currentColor"
    />
  </svg>
</template>

<style>
.base-icon {
  display: inline-block;
  flex-shrink: 0;
  width: 1rem;
  height: 1rem;
  vertical-align: baseline;
}
</style>
