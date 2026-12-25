<template>
  <div class="empty-message">
    <slot />
  </div>
</template>

<style scoped>
.empty-message {
  font-size: 13px;
  color: var(--app-text-muted);
}
</style>
