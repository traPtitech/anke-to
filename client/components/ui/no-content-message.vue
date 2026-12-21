<template>
  <div class="empty-message">
    <slot />
  </div>
</template>

<style lang="scss" scoped>
.empty-message {
  color: var(--app-text-muted);
  font-size: 13px;
}
</style>
