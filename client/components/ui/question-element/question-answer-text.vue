<script setup lang="ts">
defineProps<{
  value?: string | number;
}>();
</script>

<template>
  <span class="answer-text">
    <slot>
      {{ value }}
    </slot>
  </span>
</template>

<style scoped>
.answer-text {
  display: inline-block;
  max-width: 100%;
  font-size: 15px;
  line-height: 1.6;
  color: var(--app-text);
  overflow-wrap: anywhere;
  white-space: pre-wrap;
}
</style>
