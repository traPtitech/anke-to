<template>
  <div class="questionnaire-label">
    <slot></slot>
  </div>
</template>

<style scoped>
.questionnaire-label {
  margin-bottom: 4px;
  font-size: 12px;
  font-weight: 600;
  color: var(--app-text-muted);
  text-transform: uppercase;
  letter-spacing: 0.04em;
}
</style>
